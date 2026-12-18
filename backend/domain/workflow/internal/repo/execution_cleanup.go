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
	"time"

	"gorm.io/gorm"

	"github.com/coze-dev/coze-studio/backend/domain/workflow/internal/repo/dal/model"
)

const defaultCleanupBatchSize = 1000

func deleteExpiredByIDs(ctx context.Context, db *gorm.DB, modelPtr any, beforeTS int64, batchSize int) (int64, error) {
	var totalDeleted int64
	for {
		if ctx.Err() != nil {
			return totalDeleted, ctx.Err()
		}

		var ids []int64
		if err := db.WithContext(ctx).
			Model(modelPtr).
			Where("created_at < ?", beforeTS).
			Limit(batchSize).
			Pluck("id", &ids).Error; err != nil {
			return totalDeleted, err
		}

		if len(ids) == 0 {
			break
		}

		res := db.WithContext(ctx).Where("id IN ?", ids).Delete(modelPtr)
		if res.Error != nil {
			return totalDeleted, res.Error
		}
		totalDeleted += res.RowsAffected

		if len(ids) < batchSize {
			break
		}

		// Yield briefly between batches to reduce DB I/O pressure on live workflows.
		select {
		case <-ctx.Done():
			return totalDeleted, ctx.Err()
		case <-time.After(50 * time.Millisecond):
		}
	}
	return totalDeleted, nil
}

// RemoveExpiredExecutions deletes expired node_execution and workflow_execution rows in batches.
func RemoveExpiredExecutions(ctx context.Context, db *gorm.DB, beforeTS int64, batchSize int) (int64, int64, error) {
	if db == nil {
		return 0, 0, nil
	}
	if batchSize <= 0 {
		batchSize = defaultCleanupBatchSize
	}

	nodeDeleted, err := deleteExpiredByIDs(ctx, db, &model.NodeExecution{}, beforeTS, batchSize)
	if err != nil {
		return nodeDeleted, 0, err
	}

	wfDeleted, err := deleteExpiredByIDs(ctx, db, &model.WorkflowExecution{}, beforeTS, batchSize)
	if err != nil {
		return nodeDeleted, wfDeleted, err
	}

	return nodeDeleted, wfDeleted, nil
}
