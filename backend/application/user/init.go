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

package user

import (
	"context"
	"time"

	"gorm.io/gorm"

	"github.com/coze-dev/coze-studio/backend/domain/user/repository"
	"github.com/coze-dev/coze-studio/backend/domain/user/service"
	"github.com/coze-dev/coze-studio/backend/infra/idgen"
	"github.com/coze-dev/coze-studio/backend/infra/storage"
	"github.com/coze-dev/coze-studio/backend/pkg/logs"
)

func InitService(ctx context.Context, db *gorm.DB, oss storage.Storage, idgen idgen.IDGenerator) *UserApplicationService {
	spaceRepo := repository.NewSpaceRepo(db)
	UserApplicationSVC.DomainSVC = service.NewUserDomain(ctx, &service.Components{
		IconOSS:   oss,
		IDGen:     idgen,
		UserRepo:  repository.NewUserRepo(db),
		SpaceRepo: spaceRepo,
	})
	UserApplicationSVC.oss = oss

	if err := ensureSharedWorkspaceMigration(ctx, db, spaceRepo, idgen); err != nil {
		logs.CtxErrorf(ctx, "[InitService] ensureSharedWorkspaceMigration failed: %v", err)
	}

	return UserApplicationSVC
}

// ensureSharedWorkspaceMigration consolidates legacy per-user Personal Spaces into a single shared workspace ("工作区").
func ensureSharedWorkspaceMigration(ctx context.Context, db *gorm.DB, spaceRepo repository.SpaceRepository, idGen idgen.IDGenerator) error {
	if db == nil {
		return nil
	}
	var firstUserID int64
	_ = db.WithContext(ctx).Table("user").Select("id").Order("id ASC").Limit(1).Scan(&firstUserID).Error
	sharedSpace, err := spaceRepo.GetOrCreateSharedSpace(ctx, idGen, firstUserID)
	if err != nil {
		return err
	}
	targetSpaceID := sharedSpace.ID

	// Migrate all apps, workflows, and plugins into the shared workspace.
	for _, tbl := range []string{"app_draft", "app_release_record", "workflow_meta", "plugin_draft", "plugin"} {
		if db.Migrator().HasTable(tbl) {
			_ = db.WithContext(ctx).Table(tbl).
				Where("space_id <> ?", targetSpaceID).
				Update("space_id", targetSpaceID).Error
		}
	}

	// Ensure every existing user is a member of the shared workspace and remove redundant space memberships.
	var userIDs []int64
	if err := db.WithContext(ctx).Table("user").Pluck("id", &userIDs).Error; err == nil && len(userIDs) > 0 {
		now := time.Now().UnixMilli()
		for _, uid := range userIDs {
			var cnt int64
			_ = db.WithContext(ctx).Table("space_user").
				Where("space_id = ? AND user_id = ?", targetSpaceID, uid).
				Count(&cnt).Error
			if cnt == 0 {
				_ = db.WithContext(ctx).Table("space_user").Create(map[string]any{
					"space_id":   targetSpaceID,
					"user_id":    uid,
					"role_type":  1,
					"created_at": now,
					"updated_at": now,
				}).Error
			}
		}
		_ = db.WithContext(ctx).Table("space_user").Where("space_id <> ?", targetSpaceID).Delete(nil).Error
	}

	// Remove redundant spaces other than the shared workspace.
	_ = db.WithContext(ctx).Table("space").Where("id <> ?", targetSpaceID).Delete(nil).Error
	return nil
}
