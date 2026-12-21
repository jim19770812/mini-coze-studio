/*
 * Copyright 2025 coze-dev Authors
 *
 * Licensed under the Apache License, Version 2.0 (the "License");
 * you may not use this file except in compliance with the License.
 * You may obtain a copy of the License at
 *
 *     http://www.apache.org/licenses/LICENSE-2.0
 *
 * Unless required by applicable law or agreed to in writing, software
 * distributed under the License is distributed on an "AS IS" BASIS,
 * WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
 * See the License for the specific language governing permissions and
 * limitations under the License.
 */

package app

import (
	"context"
	"strings"
	"time"

	"gorm.io/gorm"

	"github.com/coze-dev/coze-studio/backend/application/base/ctxutil"
	"github.com/coze-dev/coze-studio/backend/domain/app/entity"
	"github.com/coze-dev/coze-studio/backend/pkg/errorx"
	"github.com/coze-dev/coze-studio/backend/types/errno"
)

const (
	appRoleAdmin  int32 = 1
	appRoleMember int32 = 2
)

type appUserRow struct {
	ID             int64 `gorm:"column:id;primaryKey;autoIncrement:true"`
	AppID          int64 `gorm:"column:app_id"`
	UserID         int64 `gorm:"column:user_id"`
	RoleType       int32 `gorm:"column:role_type"`
	RecentlyOpenAt int64 `gorm:"column:recently_open_at"`
	CreatedAt      int64 `gorm:"column:created_at"`
	UpdatedAt      int64 `gorm:"column:updated_at"`
}

func (appUserRow) TableName() string {
	return "app_user"
}

type AppMemberDTO struct {
	UserID     string `json:"user_id"`
	Name       string `json:"name"`
	UniqueName string `json:"unique_name"`
	Email      string `json:"email"`
	AvatarURL  string `json:"avatar_url"`
	RoleType   int32  `json:"role_type"`
	IsAdmin    bool   `json:"is_admin"`
	CreatedAt  int64  `json:"created_at"`
}

type CandidateUserDTO struct {
	UserID        string `json:"user_id"`
	Name          string `json:"name"`
	UniqueName    string `json:"unique_name"`
	Email         string `json:"email"`
	AvatarURL     string `json:"avatar_url"`
	AlreadyMember bool   `json:"already_member"`
}

type AppMembersData struct {
	AppID   string          `json:"app_id"`
	IsAdmin bool            `json:"is_admin"`
	Members []*AppMemberDTO `json:"members"`
}

type userRow struct {
	ID         int64  `gorm:"column:id"`
	Name       string `gorm:"column:name"`
	UniqueName string `gorm:"column:unique_name"`
	Email      string `gorm:"column:email"`
	IconURI    string `gorm:"column:icon_uri"`
}

// ensureAppAdminMembers backfills app_user admin records for all existing draft apps on startup.
func ensureAppAdminMembers(ctx context.Context, db *gorm.DB) error {
	if db == nil {
		return nil
	}
	type appOwnerRow struct {
		ID      int64 `gorm:"column:id"`
		OwnerID int64 `gorm:"column:owner_id"`
	}
	var apps []appOwnerRow
	if err := db.WithContext(ctx).Table("app_draft").
		Select("id, owner_id").
		Where("deleted_at IS NULL").
		Find(&apps).Error; err != nil {
		return err
	}
	now := time.Now().UnixMilli()
	for _, a := range apps {
		if a.ID <= 0 || a.OwnerID <= 0 {
			continue
		}
		var cnt int64
		_ = db.WithContext(ctx).Model(&appUserRow{}).
			Where("app_id = ? AND user_id = ?", a.ID, a.OwnerID).
			Count(&cnt).Error
		if cnt == 0 {
			_ = db.WithContext(ctx).Create(&appUserRow{
				AppID:     a.ID,
				UserID:    a.OwnerID,
				RoleType:  appRoleAdmin,
				CreatedAt: now,
				UpdatedAt: now,
			}).Error
		} else {
			_ = db.WithContext(ctx).Model(&appUserRow{}).
				Where("app_id = ? AND user_id = ? AND role_type <> ?", a.ID, a.OwnerID, appRoleAdmin).
				Update("role_type", appRoleAdmin).Error
		}
	}
	return nil
}

func (a *APPApplicationService) ensureAppMember(ctx context.Context, appID, userID int64, roleType int32) error {
	if a.db == nil || appID <= 0 || userID <= 0 {
		return nil
	}
	var existing appUserRow
	err := a.db.WithContext(ctx).
		Where("app_id = ? AND user_id = ?", appID, userID).
		First(&existing).Error
	if err == nil {
		return nil
	}
	now := time.Now().UnixMilli()
	openAt := int64(0)
	if roleType == appRoleAdmin {
		openAt = now
	}
	return a.db.WithContext(ctx).Create(&appUserRow{
		AppID:          appID,
		UserID:         userID,
		RoleType:       roleType,
		RecentlyOpenAt: openAt,
		CreatedAt:      now,
		UpdatedAt:      now,
	}).Error
}

func (a *APPApplicationService) recordAppRecentlyOpen(ctx context.Context, appID, userID, nowMS int64) {
	if a.db == nil || appID <= 0 || userID <= 0 || nowMS <= 0 {
		return
	}
	res := a.db.WithContext(ctx).Model(&appUserRow{}).
		Where("app_id = ? AND user_id = ?", appID, userID).
		Update("recently_open_at", nowMS)
	if res.Error != nil || res.RowsAffected > 0 {
		return
	}
	var ownerID int64
	if err := a.db.WithContext(ctx).Table("app_draft").
		Select("owner_id").
		Where("id = ? AND deleted_at IS NULL", appID).
		Scan(&ownerID).Error; err == nil && ownerID == userID {
		_ = a.db.WithContext(ctx).Create(&appUserRow{
			AppID:          appID,
			UserID:         userID,
			RoleType:       appRoleAdmin,
			RecentlyOpenAt: nowMS,
			CreatedAt:      nowMS,
			UpdatedAt:      nowMS,
		}).Error
	}
}

func (a *APPApplicationService) deleteAppMembers(ctx context.Context, appID int64) {
	if a.db == nil || appID <= 0 {
		return
	}
	_ = a.db.WithContext(ctx).Where("app_id = ?", appID).Delete(&appUserRow{}).Error
}

func (a *APPApplicationService) isAppMember(ctx context.Context, app *entity.APP, userID int64) bool {
	if app != nil && app.OwnerID == userID {
		return true
	}
	if a.db == nil || app == nil {
		return false
	}
	var cnt int64
	err := a.db.WithContext(ctx).Model(&appUserRow{}).
		Where("app_id = ? AND user_id = ?", app.ID, userID).
		Count(&cnt).Error
	return err == nil && cnt > 0
}

func (a *APPApplicationService) isAppAdmin(ctx context.Context, app *entity.APP, userID int64) bool {
	if app != nil && app.OwnerID == userID {
		return true
	}
	if a.db == nil || app == nil {
		return false
	}
	var cnt int64
	err := a.db.WithContext(ctx).Model(&appUserRow{}).
		Where("app_id = ? AND user_id = ? AND role_type = ?", app.ID, userID, appRoleAdmin).
		Count(&cnt).Error
	return err == nil && cnt > 0
}

// GetAppMembers returns the member list for an app (accessible to any member of the app).
func (a *APPApplicationService) GetAppMembers(ctx context.Context, appID int64) (*AppMembersData, error) {
	draftAPP, err := a.ValidateDraftAPPAccess(ctx, appID)
	if err != nil {
		return nil, err
	}
	uid := ctxutil.GetUIDFromCtx(ctx)
	isAdmin := uid != nil && a.isAppAdmin(ctx, draftAPP, *uid)

	var rows []appUserRow
	if err := a.db.WithContext(ctx).
		Where("app_id = ?", appID).
		Order("role_type ASC, created_at ASC, id ASC").
		Find(&rows).Error; err != nil {
		return nil, err
	}

	// Ensure owner is included even if app_user was not yet backfilled.
	hasOwner := false
	userIDs := make([]int64, 0, len(rows)+1)
	for _, r := range rows {
		if r.UserID == draftAPP.OwnerID {
			hasOwner = true
		}
		userIDs = append(userIDs, r.UserID)
	}
	if !hasOwner && draftAPP.OwnerID > 0 {
		userIDs = append(userIDs, draftAPP.OwnerID)
	}

	userMap := a.loadUserRowMap(ctx, userIDs)
	members := make([]*AppMemberDTO, 0, len(rows)+1)
	if !hasOwner && draftAPP.OwnerID > 0 {
		u := userMap[draftAPP.OwnerID]
		members = append(members, a.toAppMemberDTO(ctx, draftAPP.OwnerID, u, appRoleAdmin, draftAPP.CreatedAtMS))
	}
	for _, r := range rows {
		u := userMap[r.UserID]
		role := r.RoleType
		if r.UserID == draftAPP.OwnerID {
			role = appRoleAdmin
		}
		members = append(members, a.toAppMemberDTO(ctx, r.UserID, u, role, r.CreatedAt))
	}

	return &AppMembersData{
		AppID:   toInt64Str(appID),
		IsAdmin: isAdmin,
		Members: members,
	}, nil
}

// GetCandidateUsers lists platform users matching keyword, marking existing members of the app.
func (a *APPApplicationService) GetCandidateUsers(ctx context.Context, appID int64, keyword string) ([]*CandidateUserDTO, error) {
	if _, err := a.ValidateDraftAPPAccess(ctx, appID); err != nil {
		return nil, err
	}

	var memberRows []appUserRow
	_ = a.db.WithContext(ctx).Select("user_id").Where("app_id = ?", appID).Find(&memberRows).Error
	memberSet := make(map[int64]bool, len(memberRows))
	for _, m := range memberRows {
		memberSet[m.UserID] = true
	}

	q := a.db.WithContext(ctx).Table("user").
		Select("id, name, unique_name, email, icon_uri").
		Where("deleted_at IS NULL")
	kw := strings.TrimSpace(keyword)
	if kw != "" {
		like := "%" + kw + "%"
		q = q.Where("(name LIKE ? OR email LIKE ? OR unique_name LIKE ?)", like, like, like)
	}
	var users []userRow
	if err := q.Order("id ASC").Limit(100).Find(&users).Error; err != nil {
		return nil, err
	}

	result := make([]*CandidateUserDTO, 0, len(users))
	for _, u := range users {
		avatar := ""
		if a.oss != nil && u.IconURI != "" {
			if url, err := a.oss.GetObjectUrl(ctx, u.IconURI); err == nil {
				avatar = url
			}
		}
		result = append(result, &CandidateUserDTO{
			UserID:        toInt64Str(u.ID),
			Name:          u.Name,
			UniqueName:    u.UniqueName,
			Email:         u.Email,
			AvatarURL:     avatar,
			AlreadyMember: memberSet[u.ID],
		})
	}
	return result, nil
}

// AddAppMembers adds selected users to an app (admin only).
func (a *APPApplicationService) AddAppMembers(ctx context.Context, appID int64, userIDs []int64) error {
	draftAPP, err := a.ValidateDraftAPPAccess(ctx, appID)
	if err != nil {
		return err
	}
	uid := ctxutil.GetUIDFromCtx(ctx)
	if uid == nil || !a.isAppAdmin(ctx, draftAPP, *uid) {
		return errorx.New(errno.ErrAppPermissionCode, errorx.KV(errno.APPMsgKey, "仅管理员可添加成员"))
	}

	for _, targetUID := range userIDs {
		if targetUID <= 0 || targetUID == draftAPP.OwnerID {
			continue
		}
		if err := a.ensureAppMember(ctx, appID, targetUID, appRoleMember); err != nil {
			return err
		}
	}
	return nil
}

// RemoveAppMember removes a non-admin member from an app (admin only).
func (a *APPApplicationService) RemoveAppMember(ctx context.Context, appID, targetUserID int64) error {
	draftAPP, err := a.ValidateDraftAPPAccess(ctx, appID)
	if err != nil {
		return err
	}
	uid := ctxutil.GetUIDFromCtx(ctx)
	if uid == nil || !a.isAppAdmin(ctx, draftAPP, *uid) {
		return errorx.New(errno.ErrAppPermissionCode, errorx.KV(errno.APPMsgKey, "仅管理员可移除成员"))
	}
	if targetUserID == draftAPP.OwnerID {
		return errorx.New(errno.ErrAppPermissionCode, errorx.KV(errno.APPMsgKey, "无法移除应用管理员"))
	}

	var row appUserRow
	if err := a.db.WithContext(ctx).
		Where("app_id = ? AND user_id = ?", appID, targetUserID).
		First(&row).Error; err == nil && row.RoleType == appRoleAdmin {
		return errorx.New(errno.ErrAppPermissionCode, errorx.KV(errno.APPMsgKey, "无法移除应用管理员"))
	}

	return a.db.WithContext(ctx).
		Where("app_id = ? AND user_id = ?", appID, targetUserID).
		Delete(&appUserRow{}).Error
}

func (a *APPApplicationService) loadUserRowMap(ctx context.Context, userIDs []int64) map[int64]userRow {
	res := make(map[int64]userRow)
	if a.db == nil || len(userIDs) == 0 {
		return res
	}
	var users []userRow
	_ = a.db.WithContext(ctx).Table("user").
		Select("id, name, unique_name, email, icon_uri").
		Where("id IN ?", userIDs).
		Find(&users).Error
	for _, u := range users {
		res[u.ID] = u
	}
	return res
}

func (a *APPApplicationService) toAppMemberDTO(ctx context.Context, userID int64, u userRow, roleType int32, createdAt int64) *AppMemberDTO {
	avatar := ""
	if a.oss != nil && u.IconURI != "" {
		if url, err := a.oss.GetObjectUrl(ctx, u.IconURI); err == nil {
			avatar = url
		}
	}
	name := u.Name
	if name == "" {
		name = u.Email
	}
	return &AppMemberDTO{
		UserID:     toInt64Str(userID),
		Name:       name,
		UniqueName: u.UniqueName,
		Email:      u.Email,
		AvatarURL:  avatar,
		RoleType:   roleType,
		IsAdmin:    roleType == appRoleAdmin,
		CreatedAt:  createdAt,
	}
}

func toInt64Str(v int64) string {
	if v == 0 {
		return ""
	}
	return string(int64ToBytes(v))
}

func int64ToBytes(v int64) []byte {
	if v == 0 {
		return []byte{'0'}
	}
	neg := v < 0
	if neg {
		v = -v
	}
	var buf [20]byte
	i := len(buf)
	for v > 0 {
		i--
		buf[i] = byte('0' + v%10)
		v /= 10
	}
	if neg {
		i--
		buf[i] = '-'
	}
	return buf[i:]
}
