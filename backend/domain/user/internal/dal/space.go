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

package dal

import (
	"context"
	"errors"
	"time"

	"gorm.io/gorm"

	"github.com/coze-dev/coze-studio/backend/domain/user/internal/dal/model"
	"github.com/coze-dev/coze-studio/backend/domain/user/internal/dal/query"
	"github.com/coze-dev/coze-studio/backend/infra/idgen"
	uploadEntity "github.com/coze-dev/coze-studio/backend/domain/upload/entity"
)

const (
	SharedWorkspaceName = "工作区"
	SharedWorkspaceDesc = "共享工作区"
)

func NewSpaceDAO(db *gorm.DB) *SpaceDAO {
	return &SpaceDAO{
		db:    db,
		query: query.Use(db),
	}
}

type SpaceDAO struct {
	db    *gorm.DB
	query *query.Query
}

func (dao *SpaceDAO) CreateSpace(ctx context.Context, space *model.Space) error {
	return dao.query.Space.WithContext(ctx).Create(space)
}

func (dao *SpaceDAO) GetSpaceByIDs(ctx context.Context, spaceIDs []int64) ([]*model.Space, error) {
	return dao.query.Space.WithContext(ctx).Where(
		dao.query.Space.ID.In(spaceIDs...),
	).Find()
}

// GetOrCreateSharedSpace returns the single global shared workspace ("工作区"), creating it if none exists.
func (dao *SpaceDAO) GetOrCreateSharedSpace(ctx context.Context, idGen idgen.IDGenerator, creatorID int64) (*model.Space, error) {
	var existing model.Space
	err := dao.db.WithContext(ctx).Order("id ASC").First(&existing).Error
	if err == nil {
		if existing.Name != SharedWorkspaceName || existing.Description != SharedWorkspaceDesc {
			_ = dao.db.WithContext(ctx).Model(&model.Space{}).
				Where("id = ?", existing.ID).
				Updates(map[string]any{
					"name":        SharedWorkspaceName,
					"description": SharedWorkspaceDesc,
					"updated_at":  time.Now().UnixMilli(),
				}).Error
			existing.Name = SharedWorkspaceName
			existing.Description = SharedWorkspaceDesc
		}
		return &existing, nil
	}
	if !errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, err
	}

	sid, err := idGen.GenID(ctx)
	if err != nil {
		return nil, err
	}
	now := time.Now().UnixMilli()
	sp := &model.Space{
		ID:          sid,
		Name:        SharedWorkspaceName,
		Description: SharedWorkspaceDesc,
		IconURI:     uploadEntity.EnterpriseIconURI,
		OwnerID:     creatorID,
		CreatorID:   creatorID,
		CreatedAt:   now,
		UpdatedAt:   now,
	}
	if err := dao.CreateSpace(ctx, sp); err != nil {
		return nil, err
	}
	return sp, nil
}
