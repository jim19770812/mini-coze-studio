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
	"encoding/json"
	"errors"
	"fmt"
	"strconv"

	"github.com/coze-dev/coze-studio/backend/domain/workflow/service"
	"github.com/coze-dev/coze-studio/backend/infra/cache"
)

type redisWorkflowLockPayload struct {
	UserID   string `json:"user_id"`
	UserName string `json:"user_name"`
	Email    string `json:"email"`
}

func (w *ApplicationService) checkWorkflowAppMember(ctx context.Context, userID, workflowID int64) error {
	if w.DB == nil || workflowID <= 0 || userID <= 0 {
		return nil
	}
	var appID int64
	err := w.DB.WithContext(ctx).Table("workflow_meta").
		Select("COALESCE(app_id, 0)").
		Where("id = ? AND deleted_at IS NULL", workflowID).
		Scan(&appID).Error
	if err != nil || appID <= 0 {
		return nil
	}

	var ownerID int64
	_ = w.DB.WithContext(ctx).Table("app_draft").
		Select("owner_id").
		Where("id = ? AND deleted_at IS NULL", appID).
		Scan(&ownerID).Error
	if ownerID == userID {
		return nil
	}

	var cnt int64
	_ = w.DB.WithContext(ctx).Table("app_user").
		Where("app_id = ? AND user_id = ?", appID, userID).
		Count(&cnt).Error
	if cnt > 0 {
		return nil
	}
	return errors.New("您不是该应用的协作用户，无权限操作此流程")
}

func (w *ApplicationService) checkWorkflowNotLockedByOther(ctx context.Context, userID, workflowID int64) error {
	if w.Cache == nil || workflowID <= 0 || userID <= 0 {
		return nil
	}
	raw, err := w.Cache.Get(ctx, fmt.Sprintf("workflow:lock:%d", workflowID)).Result()
	if err != nil {
		if errors.Is(err, cache.Nil) {
			return nil
		}
		return nil
	}
	var payload redisWorkflowLockPayload
	if err := json.Unmarshal([]byte(raw), &payload); err != nil {
		return nil
	}
	if payload.UserID != "" && payload.UserID != strconv.FormatInt(userID, 10) {
		label := payload.UserName
		if label == "" {
			label = payload.Email
		}
		if label == "" {
			label = payload.UserID
		}
		return fmt.Errorf("流程正在被 %s 锁定，当前为只读状态，无法保存或修改", label)
	}
	return nil
}

func (w *ApplicationService) fillVersionAdminFlags(ctx context.Context, appID *int64, list []*service.PublishedVersionSummary) {
	if w.DB == nil || appID == nil || *appID <= 0 || len(list) == 0 {
		return
	}
	adminSet := make(map[int64]bool)
	var ownerID int64
	if err := w.DB.WithContext(ctx).Table("app_draft").
		Select("owner_id").
		Where("id = ? AND deleted_at IS NULL", *appID).
		Scan(&ownerID).Error; err == nil && ownerID > 0 {
		adminSet[ownerID] = true
	}
	var adminIDs []int64
	if err := w.DB.WithContext(ctx).Table("app_user").
		Where("app_id = ? AND role_type = 1", *appID).
		Pluck("user_id", &adminIDs).Error; err == nil {
		for _, id := range adminIDs {
			adminSet[id] = true
		}
	}
	for _, item := range list {
		if item != nil && adminSet[item.CreatorID] {
			item.CreatorIsAdmin = true
		}
	}
}
