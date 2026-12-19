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

package service

import (
	"context"

	"gorm.io/gorm"

	"github.com/coze-dev/coze-studio/backend/domain/workflow/internal/repo"
)

type (
	PublishedVersionSummary = repo.PublishedVersionSummary
	PublishedVersionDetail  = repo.PublishedVersionDetail
)

func ListPublishedVersions(ctx context.Context, db *gorm.DB, workflowID int64) ([]*PublishedVersionSummary, error) {
	return repo.ListPublishedVersions(ctx, db, workflowID)
}

func GetPublishedVersionByID(ctx context.Context, db *gorm.DB, workflowID, versionID int64) (*PublishedVersionDetail, bool, error) {
	return repo.GetPublishedVersionByID(ctx, db, workflowID, versionID)
}

func ExistsWorkflowNameInScope(ctx context.Context, db *gorm.DB, spaceID int64, appID *int64, name string) (bool, error) {
	return repo.ExistsWorkflowNameInScope(ctx, db, spaceID, appID, name)
}
