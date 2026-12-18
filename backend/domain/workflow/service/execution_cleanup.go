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

// RemoveExpiredExecutions deletes expired node_execution and workflow_execution rows before beforeTS (ms).
func RemoveExpiredExecutions(ctx context.Context, db *gorm.DB, beforeTS int64, batchSize int) (int64, int64, error) {
	return repo.RemoveExpiredExecutions(ctx, db, beforeTS, batchSize)
}
