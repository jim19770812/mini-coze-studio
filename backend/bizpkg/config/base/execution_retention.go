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

package base

import (
	"context"
	"errors"
	"fmt"

	"github.com/coze-dev/coze-studio/backend/pkg/kvstore"
	"github.com/coze-dev/coze-studio/backend/types/consts"
)

const (
	executionRetentionKey        = "execution_retention"
	DefaultExecutionRetentionDays = 7
	MinExecutionRetentionDays     = 1
	MaxExecutionRetentionDays     = 3650
)

type ExecutionRetentionConfig struct {
	RetentionDays int `json:"retention_days"`
}

// GetExecutionRetentionDays returns the configured execution retention days, defaulting to 7.
func (c *BaseConfig) GetExecutionRetentionDays(ctx context.Context) (int, error) {
	if c == nil || c.retention == nil {
		return DefaultExecutionRetentionDays, nil
	}
	conf, err := c.retention.Get(ctx, consts.BaseConfigNameSpace, executionRetentionKey)
	if err != nil {
		if errors.Is(err, kvstore.ErrKeyNotFound) {
			return DefaultExecutionRetentionDays, nil
		}
		return DefaultExecutionRetentionDays, err
	}
	if conf == nil || conf.RetentionDays < MinExecutionRetentionDays {
		return DefaultExecutionRetentionDays, nil
	}
	return conf.RetentionDays, nil
}

// SaveExecutionRetentionDays persists the execution retention days after validating bounds.
func (c *BaseConfig) SaveExecutionRetentionDays(ctx context.Context, days int) error {
	if days < MinExecutionRetentionDays || days > MaxExecutionRetentionDays {
		return fmt.Errorf("retention_days must be between %d and %d", MinExecutionRetentionDays, MaxExecutionRetentionDays)
	}
	return c.retention.Save(ctx, consts.BaseConfigNameSpace, executionRetentionKey, &ExecutionRetentionConfig{
		RetentionDays: days,
	})
}
