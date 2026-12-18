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

package kvstore

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

type testPayload struct {
	Name  string `json:"name"`
	Count int    `json:"count"`
}

func TestKVStoreCRUD(t *testing.T) {
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	require.NoError(t, err)
	require.NoError(t, db.AutoMigrate(&kvEntry{}))

	store := New[testPayload](db)
	ctx := context.Background()

	// Get non-existent key
	_, err = store.Get(ctx, "ns1", "missing")
	assert.ErrorIs(t, err, ErrKeyNotFound)

	// Save (insert)
	err = store.Save(ctx, "ns1", "k1", &testPayload{Name: "alpha", Count: 1})
	require.NoError(t, err)

	got, err := store.Get(ctx, "ns1", "k1")
	require.NoError(t, err)
	assert.Equal(t, &testPayload{Name: "alpha", Count: 1}, got)

	// Save (upsert / on conflict update)
	err = store.Save(ctx, "ns1", "k1", &testPayload{Name: "beta", Count: 2})
	require.NoError(t, err)

	got, err = store.Get(ctx, "ns1", "k1")
	require.NoError(t, err)
	assert.Equal(t, &testPayload{Name: "beta", Count: 2}, got)

	// Delete
	err = store.Delete(ctx, "ns1", "k1")
	require.NoError(t, err)

	_, err = store.Get(ctx, "ns1", "k1")
	assert.ErrorIs(t, err, ErrKeyNotFound)
}
