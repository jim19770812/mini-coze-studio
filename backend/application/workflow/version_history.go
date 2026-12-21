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

package workflow

import (
	"context"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	resource "github.com/coze-dev/coze-studio/backend/api/model/resource/common"
	"github.com/coze-dev/coze-studio/backend/application/base/ctxutil"
	search "github.com/coze-dev/coze-studio/backend/domain/search/entity"
	"github.com/coze-dev/coze-studio/backend/domain/workflow/entity/vo"
	"github.com/coze-dev/coze-studio/backend/domain/workflow/service"
	"github.com/coze-dev/coze-studio/backend/pkg/lang/ptr"
	"github.com/coze-dev/coze-studio/backend/pkg/logs"
)

type PublishedVersionListData struct {
	VersionList   []*service.PublishedVersionSummary `json:"version_list"`
	LatestVersion string                             `json:"latest_version"`
}

type RevertVersionData struct {
	WorkflowID string `json:"workflow_id"`
	VersionID  string `json:"version_id"`
	Version    string `json:"version"`
}

type SaveAsWorkflowData struct {
	WorkflowID string `json:"workflow_id"`
	Name       string `json:"name"`
}

type versionCreatorRow struct {
	ID    int64  `gorm:"column:id"`
	Email string `gorm:"column:email"`
	Name  string `gorm:"column:name"`
}

func (versionCreatorRow) TableName() string {
	return "user"
}

func (w *ApplicationService) fillVersionCreatorNames(ctx context.Context, list []*service.PublishedVersionSummary) {
	if len(list) == 0 || w.DB == nil {
		return
	}
	idSet := make(map[int64]struct{}, len(list))
	ids := make([]int64, 0, len(list))
	for _, item := range list {
		if item.CreatorID <= 0 {
			continue
		}
		if _, ok := idSet[item.CreatorID]; !ok {
			idSet[item.CreatorID] = struct{}{}
			ids = append(ids, item.CreatorID)
		}
	}
	if len(ids) == 0 {
		return
	}

	var users []versionCreatorRow
	if err := w.DB.WithContext(ctx).Select("id", "email", "name").Where("id IN ?", ids).Find(&users).Error; err != nil {
		logs.CtxWarnf(ctx, "[VersionHistory] query creators failed: %v", err)
		return
	}
	userMap := make(map[int64]string, len(users))
	for _, u := range users {
		if u.Email != "" {
			userMap[u.ID] = u.Email
		} else if u.Name != "" {
			userMap[u.ID] = u.Name
		}
	}
	for _, item := range list {
		if label, ok := userMap[item.CreatorID]; ok {
			item.CreatorName = label
		}
	}
}

func (w *ApplicationService) validateWorkflowAccessInSpace(ctx context.Context, spaceID, workflowID int64) (*vo.Meta, error) {
	uID := ctxutil.MustGetUIDFromCtx(ctx)
	if err := checkUserSpace(ctx, uID, spaceID); err != nil {
		return nil, err
	}
	wf, err := GetWorkflowDomainSVC().Get(ctx, &vo.GetPolicy{
		ID:       workflowID,
		MetaOnly: true,
	})
	if err != nil {
		return nil, err
	}
	if wf == nil || wf.Meta == nil {
		return nil, fmt.Errorf("workflow %d not found", workflowID)
	}
	if wf.SpaceID != spaceID {
		return nil, errors.New("workflow does not belong to current space")
	}
	if err := w.checkWorkflowAppMember(ctx, uID, workflowID); err != nil {
		return nil, err
	}
	return wf.Meta, nil
}

// GetPublishedVersionList returns all published versions for a workflow ordered newest first.
func (w *ApplicationService) GetPublishedVersionList(ctx context.Context, spaceID, workflowID int64) (*PublishedVersionListData, error) {
	meta, err := w.validateWorkflowAccessInSpace(ctx, spaceID, workflowID)
	if err != nil {
		return nil, err
	}

	list, err := service.ListPublishedVersions(ctx, w.DB, workflowID)
	if err != nil {
		return nil, err
	}
	w.fillVersionCreatorNames(ctx, list)
	w.fillVersionAdminFlags(ctx, meta.AppID, list)

	latestVer := ""
	if meta.LatestPublishedVersion != nil {
		latestVer = *meta.LatestPublishedVersion
	}

	return &PublishedVersionListData{
		VersionList:   list,
		LatestVersion: latestVer,
	}, nil
}

// GetPublishedVersionDetail returns full canvas schema for a single published version (for read-only preview).
func (w *ApplicationService) GetPublishedVersionDetail(ctx context.Context, spaceID, workflowID, versionID int64) (*service.PublishedVersionDetail, error) {
	meta, err := w.validateWorkflowAccessInSpace(ctx, spaceID, workflowID)
	if err != nil {
		return nil, err
	}

	detail, existed, err := service.GetPublishedVersionByID(ctx, w.DB, workflowID, versionID)
	if err != nil {
		return nil, err
	}
	if !existed || detail == nil {
		return nil, fmt.Errorf("published version %d not found", versionID)
	}
	w.fillVersionCreatorNames(ctx, []*service.PublishedVersionSummary{&detail.PublishedVersionSummary})
	w.fillVersionAdminFlags(ctx, meta.AppID, []*service.PublishedVersionSummary{&detail.PublishedVersionSummary})
	return detail, nil
}

// RevertToPublishedVersion overwrites current workflow_draft using the target published version canvas.
func (w *ApplicationService) RevertToPublishedVersion(ctx context.Context, spaceID, workflowID, versionID int64) (*RevertVersionData, error) {
	if _, err := w.validateWorkflowAccessInSpace(ctx, spaceID, workflowID); err != nil {
		return nil, err
	}
	if err := w.checkWorkflowNotLockedByOther(ctx, ctxutil.MustGetUIDFromCtx(ctx), workflowID); err != nil {
		return nil, err
	}

	detail, existed, err := service.GetPublishedVersionByID(ctx, w.DB, workflowID, versionID)
	if err != nil {
		return nil, err
	}
	if !existed || detail == nil {
		return nil, fmt.Errorf("published version %d not found", versionID)
	}

	if err := GetWorkflowDomainSVC().Save(ctx, workflowID, detail.Canvas); err != nil {
		return nil, err
	}

	return &RevertVersionData{
		WorkflowID: strconv.FormatInt(workflowID, 10),
		VersionID:  strconv.FormatInt(detail.ID, 10),
		Version:    detail.Version,
	}, nil
}

// SaveAsWorkflowFromVersion creates a brand new workflow in the same space/app initialized from a published version canvas.
func (w *ApplicationService) SaveAsWorkflowFromVersion(ctx context.Context, spaceID, workflowID, versionID int64, newName, desc string) (*SaveAsWorkflowData, error) {
	trimmedName := strings.TrimSpace(newName)
	if trimmedName == "" || utf8.RuneCountInString(trimmedName) > 255 {
		return nil, errors.New("流程名称不能为空且长度不能超过255个字符")
	}

	meta, err := w.validateWorkflowAccessInSpace(ctx, spaceID, workflowID)
	if err != nil {
		return nil, err
	}

	exists, err := service.ExistsWorkflowNameInScope(ctx, w.DB, spaceID, meta.AppID, trimmedName)
	if err != nil {
		return nil, err
	}
	if exists {
		return nil, fmt.Errorf("流程名称「%s」已存在，请更换名称", trimmedName)
	}

	detail, existed, err := service.GetPublishedVersionByID(ctx, w.DB, workflowID, versionID)
	if err != nil {
		return nil, err
	}
	if !existed || detail == nil {
		return nil, fmt.Errorf("published version %d not found", versionID)
	}

	uID := ctxutil.MustGetUIDFromCtx(ctx)
	finalDesc := strings.TrimSpace(desc)
	if finalDesc == "" {
		finalDesc = meta.Desc
	}

	wfCreate := &vo.MetaCreate{
		CreatorID:        uID,
		SpaceID:          spaceID,
		ContentType:      meta.ContentType,
		Name:             trimmedName,
		Desc:             finalDesc,
		IconURI:          meta.IconURI,
		AppID:            meta.AppID,
		Mode:             meta.Mode,
		InitCanvasSchema: detail.Canvas,
	}

	newID, err := GetWorkflowDomainSVC().Create(ctx, wfCreate)
	if err != nil {
		return nil, err
	}

	if err := PublishWorkflowResource(ctx, newID, ptr.Of(int32(wfCreate.Mode)), search.Created, &search.ResourceDocument{
		Name:          &wfCreate.Name,
		APPID:         wfCreate.AppID,
		SpaceID:       &wfCreate.SpaceID,
		OwnerID:       &wfCreate.CreatorID,
		PublishStatus: ptr.Of(resource.PublishStatus_UnPublished),
		CreateTimeMS:  ptr.Of(time.Now().UnixMilli()),
	}); err != nil {
		logs.CtxWarnf(ctx, "[VersionHistory] publish resource for new workflow %d failed: %v", newID, err)
	}

	return &SaveAsWorkflowData{
		WorkflowID: strconv.FormatInt(newID, 10),
		Name:       trimmedName,
	}, nil
}
