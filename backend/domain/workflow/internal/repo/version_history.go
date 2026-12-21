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

package repo

import (
	"context"
	"errors"
	"fmt"

	"gorm.io/gorm"

	"github.com/coze-dev/coze-studio/backend/domain/workflow/internal/repo/dal/model"
)

type PublishedVersionSummary struct {
	ID                 int64  `json:"version_id,string"`
	WorkflowID         int64  `json:"workflow_id,string"`
	Version            string `json:"version"`
	VersionDescription string `json:"version_description"`
	CreatorID          int64  `json:"creator_id,string"`
	CreatorName        string `json:"creator_name"`
	CreatorIsAdmin     bool   `json:"creator_is_admin"`
	CreatedAt          int64  `json:"created_at"`
	CommitID           string `json:"commit_id"`
}

type PublishedVersionDetail struct {
	PublishedVersionSummary
	Canvas       string `json:"schema"`
	InputParams  string `json:"input_params"`
	OutputParams string `json:"output_params"`
}

// ListPublishedVersions returns all published versions of a workflow ordered newest first,
// explicitly selecting only metadata columns (excluding large canvas JSON).
func ListPublishedVersions(ctx context.Context, db *gorm.DB, workflowID int64) ([]*PublishedVersionSummary, error) {
	if db == nil {
		return nil, fmt.Errorf("db is nil")
	}

	var rows []*model.WorkflowVersion
	err := db.WithContext(ctx).
		Model(&model.WorkflowVersion{}).
		Select("id", "workflow_id", "version", "version_description", "creator_id", "created_at", "commit_id").
		Where("workflow_id = ?", workflowID).
		Order("created_at DESC, id DESC").
		Find(&rows).Error
	if err != nil {
		return nil, fmt.Errorf("list published versions failed: %w", err)
	}

	result := make([]*PublishedVersionSummary, 0, len(rows))
	for _, r := range rows {
		result = append(result, &PublishedVersionSummary{
			ID:                 r.ID,
			WorkflowID:         r.WorkflowID,
			Version:            r.Version,
			VersionDescription: r.VersionDescription,
			CreatorID:          r.CreatorID,
			CreatedAt:          r.CreatedAt,
			CommitID:           r.CommitID,
		})
	}
	return result, nil
}

// GetPublishedVersionByID fetches a single published version by primary key and workflow ownership.
func GetPublishedVersionByID(ctx context.Context, db *gorm.DB, workflowID, versionID int64) (*PublishedVersionDetail, bool, error) {
	if db == nil {
		return nil, false, fmt.Errorf("db is nil")
	}

	var row model.WorkflowVersion
	err := db.WithContext(ctx).
		Where("id = ? AND workflow_id = ?", versionID, workflowID).
		First(&row).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, false, nil
		}
		return nil, false, fmt.Errorf("get published version failed: %w", err)
	}

	return &PublishedVersionDetail{
		PublishedVersionSummary: PublishedVersionSummary{
			ID:                 row.ID,
			WorkflowID:         row.WorkflowID,
			Version:            row.Version,
			VersionDescription: row.VersionDescription,
			CreatorID:          row.CreatorID,
			CreatedAt:          row.CreatedAt,
			CommitID:           row.CommitID,
		},
		Canvas:       row.Canvas,
		InputParams:  row.InputParams,
		OutputParams: row.OutputParams,
	}, true, nil
}

// ExistsWorkflowNameInScope checks whether a workflow with the given name already exists in the same space/app.
func ExistsWorkflowNameInScope(ctx context.Context, db *gorm.DB, spaceID int64, appID *int64, name string) (bool, error) {
	if db == nil {
		return false, fmt.Errorf("db is nil")
	}

	q := db.WithContext(ctx).Model(&model.WorkflowMeta{}).
		Where("space_id = ? AND name = ?", spaceID, name)
	if appID != nil && *appID > 0 {
		q = q.Where("app_id = ?", *appID)
	} else {
		q = q.Where("app_id = 0 OR app_id IS NULL")
	}

	var count int64
	if err := q.Count(&count).Error; err != nil {
		return false, fmt.Errorf("check workflow name failed: %w", err)
	}
	return count > 0, nil
}
