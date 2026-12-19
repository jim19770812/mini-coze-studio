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

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"

	"github.com/coze-dev/coze-studio/backend/domain/workflow/internal/repo/dal/model"
)

func setupVersionHistoryTestDB(t *testing.T) *gorm.DB {
	t.Helper()
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	require.NoError(t, err)
	require.NoError(t, db.AutoMigrate(&model.WorkflowVersion{}, &model.WorkflowMeta{}))
	return db
}

func TestListPublishedVersions(t *testing.T) {
	db := setupVersionHistoryTestDB(t)
	ctx := context.Background()

	seed := []*model.WorkflowVersion{
		{
			ID:                 1,
			WorkflowID:         100,
			Version:            "v0.0.1",
			VersionDescription: "initial release",
			Canvas:             `{"nodes":[{"id":"start"}],"edges":[]}`,
			CreatorID:          10,
			CreatedAt:          1700000001000,
			CommitID:           "c1",
		},
		{
			ID:                 2,
			WorkflowID:         100,
			Version:            "v0.0.2",
			VersionDescription: "",
			Canvas:             `{"nodes":[{"id":"start"},{"id":"llm"}],"edges":[]}`,
			CreatorID:          11,
			CreatedAt:          1700000002000,
			CommitID:           "c2",
		},
		{
			ID:                 3,
			WorkflowID:         100,
			Version:            "v0.0.3",
			VersionDescription: "same timestamp higher id",
			Canvas:             `{"nodes":[{"id":"start"},{"id":"end"}],"edges":[]}`,
			CreatorID:          10,
			CreatedAt:          1700000002000,
			CommitID:           "c3",
		},
		{
			ID:                 4,
			WorkflowID:         200,
			Version:            "v1.0.0",
			VersionDescription: "other workflow",
			Canvas:             `{"nodes":[],"edges":[]}`,
			CreatorID:          12,
			CreatedAt:          1700000009000,
			CommitID:           "c4",
		},
	}
	for _, row := range seed {
		require.NoError(t, db.Create(row).Error)
	}

	// Verify ordering: created_at DESC, id DESC; isolated by workflow_id
	list, err := ListPublishedVersions(ctx, db, 100)
	require.NoError(t, err)
	require.Len(t, list, 3)
	assert.Equal(t, int64(3), list[0].ID)
	assert.Equal(t, "v0.0.3", list[0].Version)
	assert.Equal(t, int64(2), list[1].ID)
	assert.Equal(t, "v0.0.2", list[1].Version)
	assert.Equal(t, "", list[1].VersionDescription)
	assert.Equal(t, int64(1), list[2].ID)
	assert.Equal(t, "v0.0.1", list[2].Version)

	// Empty workflow returns empty slice without error
	emptyList, err := ListPublishedVersions(ctx, db, 999)
	require.NoError(t, err)
	assert.Empty(t, emptyList)
}

func TestGetPublishedVersionByID(t *testing.T) {
	db := setupVersionHistoryTestDB(t)
	ctx := context.Background()

	require.NoError(t, db.Create(&model.WorkflowVersion{
		ID:                 10,
		WorkflowID:         100,
		Version:            "v1.0.0",
		VersionDescription: "prod snapshot",
		Canvas:             `{"nodes":[{"id":"100001"}],"edges":[]}`,
		InputParams:        `[{"name":"q","type":"string"}]`,
		OutputParams:       `[{"name":"a","type":"string"}]`,
		CreatorID:          42,
		CreatedAt:          1700000005000,
		CommitID:           "commit-10",
	}).Error)

	// Matching workflow_id + version_id returns full detail including Canvas
	detail, existed, err := GetPublishedVersionByID(ctx, db, 100, 10)
	require.NoError(t, err)
	require.True(t, existed)
	require.NotNil(t, detail)
	assert.Equal(t, "v1.0.0", detail.Version)
	assert.Equal(t, `{"nodes":[{"id":"100001"}],"edges":[]}`, detail.Canvas)
	assert.Equal(t, `[{"name":"q","type":"string"}]`, detail.InputParams)
	assert.Equal(t, `[{"name":"a","type":"string"}]`, detail.OutputParams)

	// Cross-workflow access is blocked (ownership isolation)
	otherDetail, otherExisted, err := GetPublishedVersionByID(ctx, db, 200, 10)
	require.NoError(t, err)
	assert.False(t, otherExisted)
	assert.Nil(t, otherDetail)

	// Non-existent version returns existed=false
	missingDetail, missingExisted, err := GetPublishedVersionByID(ctx, db, 100, 999)
	require.NoError(t, err)
	assert.False(t, missingExisted)
	assert.Nil(t, missingDetail)
}

func TestExistsWorkflowNameInScope(t *testing.T) {
	db := setupVersionHistoryTestDB(t)
	ctx := context.Background()

	app1 := int64(501)
	app2 := int64(502)

	require.NoError(t, db.Create(&model.WorkflowMeta{
		ID:          1,
		Name:        "order_flow",
		Description: "desc",
		IconURI:     "icon",
		SpaceID:     10,
		AppID:       app1,
		CreatorID:   1,
		AuthorID:    1,
	}).Error)
	require.NoError(t, db.Create(&model.WorkflowMeta{
		ID:          2,
		Name:        "standalone_flow",
		Description: "desc",
		IconURI:     "icon",
		SpaceID:     10,
		AppID:       0,
		CreatorID:   1,
		AuthorID:    1,
	}).Error)

	// Same space + same app => exists
	exists, err := ExistsWorkflowNameInScope(ctx, db, 10, &app1, "order_flow")
	require.NoError(t, err)
	assert.True(t, exists)

	// Same space + different app => does not exist
	exists, err = ExistsWorkflowNameInScope(ctx, db, 10, &app2, "order_flow")
	require.NoError(t, err)
	assert.False(t, exists)

	// Different space + same app => does not exist
	exists, err = ExistsWorkflowNameInScope(ctx, db, 20, &app1, "order_flow")
	require.NoError(t, err)
	assert.False(t, exists)

	// Standalone (appID == nil) checks app_id = 0 OR NULL
	exists, err = ExistsWorkflowNameInScope(ctx, db, 10, nil, "standalone_flow")
	require.NoError(t, err)
	assert.True(t, exists)

	exists, err = ExistsWorkflowNameInScope(ctx, db, 10, nil, "order_flow")
	require.NoError(t, err)
	assert.False(t, exists)

	// Soft-deleted workflow name can be reused
	require.NoError(t, db.Delete(&model.WorkflowMeta{}, 1).Error)
	exists, err = ExistsWorkflowNameInScope(ctx, db, 10, &app1, "order_flow")
	require.NoError(t, err)
	assert.False(t, exists)
}
