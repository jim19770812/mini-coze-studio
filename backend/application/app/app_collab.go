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
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/coze-dev/coze-studio/backend/application/base/ctxutil"
	bizConf "github.com/coze-dev/coze-studio/backend/bizpkg/config"
	"github.com/coze-dev/coze-studio/backend/bizpkg/config/base"
	"github.com/coze-dev/coze-studio/backend/infra/cache"
	"github.com/coze-dev/coze-studio/backend/pkg/errorx"
	"github.com/coze-dev/coze-studio/backend/types/errno"
)

type WorkflowLockInfo struct {
	WorkflowID string `json:"workflow_id"`
	UserID     string `json:"user_id"`
	UserName   string `json:"user_name"`
	Email      string `json:"email"`
	IsAdmin    bool   `json:"is_admin"`
	LockedAt   int64  `json:"locked_at"`
}

type WorkflowLockResult struct {
	LockedBySelf  bool              `json:"locked_by_self"`
	LockedByOther bool              `json:"locked_by_other"`
	Lock          *WorkflowLockInfo `json:"lock,omitempty"`
	TTLSeconds    int               `json:"ttl_seconds"`
}

type AppCollabPollData struct {
	AppID                     string                       `json:"app_id"`
	IsAdmin                   bool                         `json:"is_admin"`
	Members                   []*AppMemberDTO              `json:"members"`
	WorkflowLocks             map[string]*WorkflowLockInfo `json:"workflow_locks"`
	WorkflowSignature         string                       `json:"workflow_signature"`
	WorkflowLockTTLSeconds    int                          `json:"workflow_lock_ttl_seconds"`
	CollabPollIntervalSeconds int                          `json:"collab_poll_interval_seconds"`
}

func workflowLockKey(workflowID int64) string {
	return fmt.Sprintf("workflow:lock:%d", workflowID)
}

func (a *APPApplicationService) getCollabSettings(ctx context.Context) (int, int) {
	cfg, err := bizConf.Base().GetCollabConfig(ctx)
	if err != nil || cfg == nil {
		return base.DefaultWorkflowLockTTLSeconds, base.DefaultCollabPollIntervalSeconds
	}
	return cfg.WorkflowLockTTLSeconds, cfg.CollabPollIntervalSeconds
}

func (a *APPApplicationService) buildCallerLockInfo(ctx context.Context, appID, workflowID, userID int64, isAdmin bool) *WorkflowLockInfo {
	userMap := a.loadUserRowMap(ctx, []int64{userID})
	u := userMap[userID]
	name := u.Name
	if name == "" {
		name = u.Email
	}
	return &WorkflowLockInfo{
		WorkflowID: toInt64Str(workflowID),
		UserID:     toInt64Str(userID),
		UserName:   name,
		Email:      u.Email,
		IsAdmin:    isAdmin,
		LockedAt:   time.Now().UnixMilli(),
	}
}

func (a *APPApplicationService) readWorkflowLock(ctx context.Context, workflowID int64) (*WorkflowLockInfo, error) {
	if a.cacheCli == nil || workflowID <= 0 {
		return nil, nil
	}
	raw, err := a.cacheCli.Get(ctx, workflowLockKey(workflowID)).Result()
	if err != nil {
		if errors.Is(err, cache.Nil) {
			return nil, nil
		}
		return nil, err
	}
	var info WorkflowLockInfo
	if err := json.Unmarshal([]byte(raw), &info); err != nil {
		return nil, nil
	}
	return &info, nil
}

// AcquireOrRenewWorkflowLock acquires a Redis SETNX lock for workflowID or renews it if already owned by the caller.
func (a *APPApplicationService) AcquireOrRenewWorkflowLock(ctx context.Context, appID, workflowID int64) (*WorkflowLockResult, error) {
	draftAPP, err := a.ValidateDraftAPPAccess(ctx, appID)
	if err != nil {
		return nil, err
	}
	uid := ctxutil.GetUIDFromCtx(ctx)
	if uid == nil {
		return nil, errorx.New(errno.ErrAppPermissionCode, errorx.KV(errno.APPMsgKey, "session is required"))
	}
	ttlSec, _ := a.getCollabSettings(ctx)
	ttl := time.Duration(ttlSec) * time.Second

	if a.cacheCli == nil {
		info := a.buildCallerLockInfo(ctx, appID, workflowID, *uid, a.isAppAdmin(ctx, draftAPP, *uid))
		return &WorkflowLockResult{
			LockedBySelf: true,
			Lock:         info,
			TTLSeconds:   ttlSec,
		}, nil
	}

	callerInfo := a.buildCallerLockInfo(ctx, appID, workflowID, *uid, a.isAppAdmin(ctx, draftAPP, *uid))
	payloadBytes, _ := json.Marshal(callerInfo)
	payload := string(payloadBytes)
	key := workflowLockKey(workflowID)

	ok, err := a.cacheCli.SetNX(ctx, key, payload, ttl).Result()
	if err != nil {
		return nil, err
	}
	if ok {
		return &WorkflowLockResult{
			LockedBySelf: true,
			Lock:         callerInfo,
			TTLSeconds:   ttlSec,
		}, nil
	}

	existing, err := a.readWorkflowLock(ctx, workflowID)
	if err != nil {
		return nil, err
	}
	if existing == nil {
		// Key expired right between SetNX and Get; try SetNX once more.
		ok2, err2 := a.cacheCli.SetNX(ctx, key, payload, ttl).Result()
		if err2 != nil {
			return nil, err2
		}
		if ok2 {
			return &WorkflowLockResult{
				LockedBySelf: true,
				Lock:         callerInfo,
				TTLSeconds:   ttlSec,
			}, nil
		}
		existing, _ = a.readWorkflowLock(ctx, workflowID)
	}

	if existing != nil && existing.UserID == callerInfo.UserID {
		_ = a.cacheCli.Set(ctx, key, payload, ttl).Err()
		return &WorkflowLockResult{
			LockedBySelf: true,
			Lock:         callerInfo,
			TTLSeconds:   ttlSec,
		}, nil
	}

	return &WorkflowLockResult{
		LockedBySelf:  false,
		LockedByOther: existing != nil,
		Lock:          existing,
		TTLSeconds:    ttlSec,
	}, nil
}

// ReleaseWorkflowLock deletes the Redis lock if it is currently owned by the caller.
func (a *APPApplicationService) ReleaseWorkflowLock(ctx context.Context, appID, workflowID int64) error {
	if _, err := a.ValidateDraftAPPAccess(ctx, appID); err != nil {
		return err
	}
	uid := ctxutil.GetUIDFromCtx(ctx)
	if uid == nil || a.cacheCli == nil || workflowID <= 0 {
		return nil
	}
	existing, err := a.readWorkflowLock(ctx, workflowID)
	if err != nil || existing == nil {
		return nil
	}
	if existing.UserID == toInt64Str(*uid) {
		_ = a.cacheCli.Del(ctx, workflowLockKey(workflowID)).Err()
	}
	return nil
}

// CheckWorkflowLockedByOther returns (lockInfo, true) if workflowID is currently locked in Redis by a user other than userID.
func (a *APPApplicationService) CheckWorkflowLockedByOther(ctx context.Context, workflowID, userID int64) (*WorkflowLockInfo, bool) {
	if a.cacheCli == nil || workflowID <= 0 {
		return nil, false
	}
	existing, err := a.readWorkflowLock(ctx, workflowID)
	if err != nil || existing == nil {
		return nil, false
	}
	if existing.UserID != "" && existing.UserID != toInt64Str(userID) {
		return existing, true
	}
	return nil, false
}

// PollAppCollaboration returns current members, per-workflow locks, and collaboration config in a single poll payload.
func (a *APPApplicationService) PollAppCollaboration(ctx context.Context, appID int64) (*AppCollabPollData, error) {
	membersData, err := a.GetAppMembers(ctx, appID)
	if err != nil {
		return nil, err
	}

	type wfMetaSigRow struct {
		ID        int64  `gorm:"column:id"`
		Name      string `gorm:"column:name"`
		UpdatedAt int64  `gorm:"column:updated_at"`
	}
	var wfRows []wfMetaSigRow
	if a.db != nil {
		_ = a.db.WithContext(ctx).Table("workflow_meta").
			Select("id, name, updated_at").
			Where("app_id = ? AND deleted_at IS NULL", appID).
			Order("id ASC").
			Find(&wfRows).Error
	}

	locks := make(map[string]*WorkflowLockInfo)
	sigParts := make([]string, 0, len(wfRows))
	for _, wf := range wfRows {
		sigParts = append(sigParts, fmt.Sprintf("%d:%s:%d", wf.ID, wf.Name, wf.UpdatedAt))
		if info, err := a.readWorkflowLock(ctx, wf.ID); err == nil && info != nil {
			locks[toInt64Str(wf.ID)] = info
		}
	}

	ttlSec, pollSec := a.getCollabSettings(ctx)
	return &AppCollabPollData{
		AppID:                     membersData.AppID,
		IsAdmin:                   membersData.IsAdmin,
		Members:                   membersData.Members,
		WorkflowLocks:             locks,
		WorkflowSignature:         strings.Join(sigParts, "|"),
		WorkflowLockTTLSeconds:    ttlSec,
		CollabPollIntervalSeconds: pollSec,
	}, nil
}
