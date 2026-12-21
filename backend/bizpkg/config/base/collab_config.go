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
	collabConfigKey = "collab_config"

	DefaultWorkflowLockTTLSeconds    = 2
	DefaultCollabPollIntervalSeconds = 3
	MinCollabSeconds                 = 1
	MaxCollabSeconds                 = 60
)

type CollabConfig struct {
	WorkflowLockTTLSeconds    int `json:"workflow_lock_ttl_seconds"`
	CollabPollIntervalSeconds int `json:"collab_poll_interval_seconds"`
}

// GetCollabConfig returns the workflow lock TTL and collaboration polling interval, falling back to defaults (2s / 3s).
func (c *BaseConfig) GetCollabConfig(ctx context.Context) (*CollabConfig, error) {
	def := &CollabConfig{
		WorkflowLockTTLSeconds:    DefaultWorkflowLockTTLSeconds,
		CollabPollIntervalSeconds: DefaultCollabPollIntervalSeconds,
	}
	if c == nil || c.collab == nil {
		return def, nil
	}
	conf, err := c.collab.Get(ctx, consts.BaseConfigNameSpace, collabConfigKey)
	if err != nil {
		if errors.Is(err, kvstore.ErrKeyNotFound) {
			return def, nil
		}
		return def, err
	}
	if conf == nil {
		return def, nil
	}
	if conf.WorkflowLockTTLSeconds < MinCollabSeconds || conf.WorkflowLockTTLSeconds > MaxCollabSeconds {
		conf.WorkflowLockTTLSeconds = DefaultWorkflowLockTTLSeconds
	}
	if conf.CollabPollIntervalSeconds < MinCollabSeconds || conf.CollabPollIntervalSeconds > MaxCollabSeconds {
		conf.CollabPollIntervalSeconds = DefaultCollabPollIntervalSeconds
	}
	return conf, nil
}

// SaveCollabConfig validates and persists the workflow lock TTL and collaboration polling interval.
func (c *BaseConfig) SaveCollabConfig(ctx context.Context, lockTTL, pollInterval int) error {
	if lockTTL < MinCollabSeconds || lockTTL > MaxCollabSeconds {
		return fmt.Errorf("workflow_lock_ttl_seconds must be between %d and %d", MinCollabSeconds, MaxCollabSeconds)
	}
	if pollInterval < MinCollabSeconds || pollInterval > MaxCollabSeconds {
		return fmt.Errorf("collab_poll_interval_seconds must be between %d and %d", MinCollabSeconds, MaxCollabSeconds)
	}
	return c.collab.Save(ctx, consts.BaseConfigNameSpace, collabConfigKey, &CollabConfig{
		WorkflowLockTTLSeconds:    lockTTL,
		CollabPollIntervalSeconds: pollInterval,
	})
}
