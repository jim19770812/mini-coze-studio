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
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"

	"github.com/coze-dev/coze-studio/backend/domain/workflow/internal/repo/dal/model"
)

func TestRemoveExpiredExecutions_FiveMinutesRetention(t *testing.T) {
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	require.NoError(t, err)
	require.NoError(t, db.AutoMigrate(&model.NodeExecution{}, &model.WorkflowExecution{}))

	now := time.Now()
	fiveMinAgo := now.Add(-5 * time.Minute).UnixMilli()
	tenMinAgo := now.Add(-10 * time.Minute).UnixMilli()
	twoMinAgo := now.Add(-2 * time.Minute).UnixMilli()

	// Seed 25 expired + 3 fresh NodeExecution rows
	for i := 1; i <= 25; i++ {
		require.NoError(t, db.Create(&model.NodeExecution{
			ID:        int64(i),
			ExecuteID: int64(i),
			NodeID:    "n1",
			NodeName:  "code",
			NodeType:  "5",
			Status:    3,
			CreatedAt: tenMinAgo,
		}).Error)
	}
	for i := 101; i <= 103; i++ {
		require.NoError(t, db.Create(&model.NodeExecution{
			ID:        int64(i),
			ExecuteID: int64(i),
			NodeID:    "n1",
			NodeName:  "code",
			NodeType:  "5",
			Status:    3,
			CreatedAt: twoMinAgo,
		}).Error)
	}

	// Seed 25 expired + 2 fresh WorkflowExecution rows
	for i := 1; i <= 25; i++ {
		require.NoError(t, db.Create(&model.WorkflowExecution{
			ID:         int64(i),
			WorkflowID: 1000,
			SpaceID:    1,
			Mode:       1,
			OperatorID: 1,
			CreatedAt:  tenMinAgo,
		}).Error)
	}
	for i := 101; i <= 102; i++ {
		require.NoError(t, db.Create(&model.WorkflowExecution{
			ID:         int64(i),
			WorkflowID: 1000,
			SpaceID:    1,
			Mode:       1,
			OperatorID: 1,
			CreatedAt:  twoMinAgo,
		}).Error)
	}

	// Use batchSize=10 to verify multi-batch deletion loop
	nodeDeleted, wfDeleted, err := RemoveExpiredExecutions(context.Background(), db, fiveMinAgo, 10)
	require.NoError(t, err)
	assert.Equal(t, int64(25), nodeDeleted)
	assert.Equal(t, int64(25), wfDeleted)

	var remainingNodes int64
	require.NoError(t, db.Model(&model.NodeExecution{}).Count(&remainingNodes).Error)
	assert.Equal(t, int64(3), remainingNodes)

	var remainingWorkflows int64
	require.NoError(t, db.Model(&model.WorkflowExecution{}).Count(&remainingWorkflows).Error)
	assert.Equal(t, int64(2), remainingWorkflows)
}
