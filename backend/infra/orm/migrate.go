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

package orm

import (
	"sync"

	"github.com/coze-dev/coze-studio/backend/pkg/logs"
)

var (
	modelsMu         sync.Mutex
	registeredModels []any
)

// RegisterModels registers GORM model structs for automatic schema migration on startup.
func RegisterModels(models ...any) {
	modelsMu.Lock()
	defer modelsMu.Unlock()
	registeredModels = append(registeredModels, models...)
}

// AutoMigrate runs GORM AutoMigrate for all registered models.
func AutoMigrate(db *DB) error {
	modelsMu.Lock()
	models := make([]any, len(registeredModels))
	copy(models, registeredModels)
	modelsMu.Unlock()

	if len(models) == 0 {
		return nil
	}

	logs.Infof("[orm] AutoMigrate running for %d models", len(models))
	return db.AutoMigrate(models...)
}
