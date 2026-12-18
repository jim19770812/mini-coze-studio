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
	"time"

	"gorm.io/gorm"

	bizConf "github.com/coze-dev/coze-studio/backend/bizpkg/config"
	"github.com/coze-dev/coze-studio/backend/bizpkg/config/base"
	"github.com/coze-dev/coze-studio/backend/domain/workflow/service"
	"github.com/coze-dev/coze-studio/backend/pkg/logs"
	"github.com/coze-dev/coze-studio/backend/pkg/safego"
)

const (
	executionCleanupInitialDelay = 1 * time.Minute
	executionCleanupInterval     = 1 * time.Hour
	executionCleanupBatchSize    = 1000
)

// RunExpiredExecutionCleanupOnce reads retention days from config and removes expired execution rows.
func RunExpiredExecutionCleanupOnce(ctx context.Context, db *gorm.DB) (int64, int64, error) {
	days := base.DefaultExecutionRetentionDays
	if baseCfg := bizConf.Base(); baseCfg != nil {
		var err error
		days, err = baseCfg.GetExecutionRetentionDays(ctx)
		if err != nil {
			logs.CtxWarnf(ctx, "[ExecutionCleanup] read retention days failed, fallback to %d: %v", base.DefaultExecutionRetentionDays, err)
			days = base.DefaultExecutionRetentionDays
		}
	}

	beforeTS := time.Now().Add(-time.Duration(days) * 24 * time.Hour).UnixMilli()
	nodeDeleted, wfDeleted, err := service.RemoveExpiredExecutions(ctx, db, beforeTS, executionCleanupBatchSize)
	if err != nil {
		logs.CtxErrorf(ctx, "[ExecutionCleanup] cleanup failed (retention_days=%d, before_ts=%d): %v", days, beforeTS, err)
		return nodeDeleted, wfDeleted, err
	}

	logs.CtxInfof(ctx, "[ExecutionCleanup] removed node=%d, workflow=%d (retention_days=%d, before_ts=%d)", nodeDeleted, wfDeleted, days, beforeTS)
	return nodeDeleted, wfDeleted, nil
}

// StartExecutionCleanupScheduler launches the background goroutine that periodically cleans expired executions.
func StartExecutionCleanupScheduler(ctx context.Context, db *gorm.DB) {
	if db == nil {
		return
	}

	safego.Go(ctx, func() {
		select {
		case <-ctx.Done():
			return
		case <-time.After(executionCleanupInitialDelay):
		}

		_, _, _ = RunExpiredExecutionCleanupOnce(ctx, db)

		ticker := time.NewTicker(executionCleanupInterval)
		defer ticker.Stop()

		for {
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
				_, _, _ = RunExpiredExecutionCleanupOnce(ctx, db)
			}
		}
	})
}
