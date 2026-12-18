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
	"archive/zip"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"strings"
	"time"

	"gorm.io/gorm"

	"github.com/coze-dev/coze-studio/backend/domain/plugin/dto"
	"github.com/coze-dev/coze-studio/backend/domain/plugin/internal/dal/model"
)

const pluginExportFileName = "plugin.json"

type pluginExportPayload struct {
	FormatVersion int                  `json:"format_version"`
	ExportedAt    int64                `json:"exported_at"`
	PluginDraft   *model.PluginDraft   `json:"plugin_draft"`
	ToolDrafts    []*model.ToolDraft   `json:"tool_drafts"`
	OnlinePlugin  *model.Plugin        `json:"online_plugin,omitempty"`
	OnlineTools   []*model.Tool        `json:"online_tools,omitempty"`
	PluginVersion *model.PluginVersion `json:"plugin_version,omitempty"`
	ToolVersions  []*model.ToolVersion `json:"tool_versions,omitempty"`
}

func sanitizePluginZipName(name string, pluginID int64) string {
	trimmed := strings.TrimSpace(name)
	if trimmed == "" {
		return fmt.Sprintf("plugin_%d.zip", pluginID)
	}
	replacer := strings.NewReplacer("/", "_", "\\", "_", ":", "_", "*", "_", "?", "_", "\"", "_", "<", "_", ">", "_", "|", "_")
	safe := replacer.Replace(trimmed)
	return fmt.Sprintf("%s_%d.zip", safe, pluginID)
}

func (p *pluginServiceImpl) ExportPluginZip(ctx context.Context, pluginID int64) (string, []byte, error) {
	var draft model.PluginDraft
	if err := p.db.WithContext(ctx).Where("id = ?", pluginID).First(&draft).Error; err != nil {
		return "", nil, fmt.Errorf("plugin draft not found: %w", err)
	}

	var toolDrafts []*model.ToolDraft
	if err := p.db.WithContext(ctx).Where("plugin_id = ?", pluginID).Find(&toolDrafts).Error; err != nil {
		return "", nil, fmt.Errorf("query tool drafts failed: %w", err)
	}

	payload := pluginExportPayload{
		FormatVersion: 1,
		ExportedAt:    time.Now().UnixMilli(),
		PluginDraft:   &draft,
		ToolDrafts:    toolDrafts,
	}

	var onlinePlugin model.Plugin
	if err := p.db.WithContext(ctx).Where("id = ?", pluginID).First(&onlinePlugin).Error; err == nil {
		payload.OnlinePlugin = &onlinePlugin

		var onlineTools []*model.Tool
		if err := p.db.WithContext(ctx).Where("plugin_id = ?", pluginID).Find(&onlineTools).Error; err != nil {
			return "", nil, fmt.Errorf("query online tools failed: %w", err)
		}
		payload.OnlineTools = onlineTools

		var pluginVer model.PluginVersion
		if err := p.db.WithContext(ctx).Where("plugin_id = ? AND version = ?", pluginID, onlinePlugin.Version).First(&pluginVer).Error; err == nil {
			payload.PluginVersion = &pluginVer
		}

		var toolVers []*model.ToolVersion
		if err := p.db.WithContext(ctx).Where("plugin_id = ? AND version = ?", pluginID, onlinePlugin.Version).Find(&toolVers).Error; err == nil {
			payload.ToolVersions = toolVers
		}
	}

	jsonBytes, err := json.MarshalIndent(payload, "", "  ")
	if err != nil {
		return "", nil, fmt.Errorf("marshal plugin payload failed: %w", err)
	}

	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	fw, err := zw.Create(pluginExportFileName)
	if err != nil {
		return "", nil, fmt.Errorf("create zip entry failed: %w", err)
	}
	if _, err := fw.Write(jsonBytes); err != nil {
		return "", nil, fmt.Errorf("write zip entry failed: %w", err)
	}
	if err := zw.Close(); err != nil {
		return "", nil, fmt.Errorf("close zip writer failed: %w", err)
	}

	pluginName := ""
	if draft.Manifest != nil {
		pluginName = draft.Manifest.NameForHuman
		if pluginName == "" {
			pluginName = draft.Manifest.NameForModel
		}
	}

	return sanitizePluginZipName(pluginName, pluginID), buf.Bytes(), nil
}

func (p *pluginServiceImpl) ImportPluginZip(ctx context.Context, spaceID, userID int64, zipBytes []byte, overwrite bool) (*dto.PluginImportResult, error) {
	zr, err := zip.NewReader(bytes.NewReader(zipBytes), int64(len(zipBytes)))
	if err != nil {
		return nil, fmt.Errorf("invalid zip archive: %w", err)
	}

	var payload *pluginExportPayload
	for _, f := range zr.File {
		if f.Name != pluginExportFileName {
			continue
		}
		rc, err := f.Open()
		if err != nil {
			return nil, fmt.Errorf("open %s failed: %w", pluginExportFileName, err)
		}
		data, readErr := io.ReadAll(rc)
		_ = rc.Close()
		if readErr != nil {
			return nil, fmt.Errorf("read %s failed: %w", pluginExportFileName, readErr)
		}
		var parsed pluginExportPayload
		if err := json.Unmarshal(data, &parsed); err != nil {
			return nil, fmt.Errorf("parse %s failed: %w", pluginExportFileName, err)
		}
		payload = &parsed
		break
	}

	if payload == nil || payload.PluginDraft == nil || payload.PluginDraft.ID <= 0 {
		return nil, fmt.Errorf("invalid plugin archive: missing %s or plugin_draft", pluginExportFileName)
	}

	draft := payload.PluginDraft
	pluginID := draft.ID
	pluginName := ""
	if draft.Manifest != nil {
		pluginName = draft.Manifest.NameForHuman
		if pluginName == "" {
			pluginName = draft.Manifest.NameForModel
		}
	}

	var existing model.PluginDraft
	err = p.db.WithContext(ctx).Where("id = ?", pluginID).First(&existing).Error
	if err == nil && !overwrite {
		return &dto.PluginImportResult{
			Conflict:   true,
			PluginID:   pluginID,
			PluginName: pluginName,
		}, nil
	}
	if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, fmt.Errorf("check existing plugin failed: %w", err)
	}

	targetSpaceID := draft.SpaceID
	if spaceID > 0 {
		targetSpaceID = spaceID
	}

	err = p.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		// Hard-delete existing records for this pluginID (including soft-deleted rows) to preserve original IDs.
		if err := tx.Unscoped().Where("plugin_id = ?", pluginID).Delete(&model.ToolVersion{}).Error; err != nil {
			return err
		}
		if err := tx.Unscoped().Where("plugin_id = ?", pluginID).Delete(&model.PluginVersion{}).Error; err != nil {
			return err
		}
		if err := tx.Unscoped().Where("plugin_id = ?", pluginID).Delete(&model.Tool{}).Error; err != nil {
			return err
		}
		if err := tx.Unscoped().Where("id = ?", pluginID).Delete(&model.Plugin{}).Error; err != nil {
			return err
		}
		if err := tx.Unscoped().Where("plugin_id = ?", pluginID).Delete(&model.ToolDraft{}).Error; err != nil {
			return err
		}
		if err := tx.Unscoped().Where("id = ?", pluginID).Delete(&model.PluginDraft{}).Error; err != nil {
			return err
		}

		draft.SpaceID = targetSpaceID
		draft.DeveloperID = userID
		draft.AppID = 0
		draft.DeletedAt = gorm.DeletedAt{}
		if err := tx.Create(draft).Error; err != nil {
			return err
		}

		if len(payload.ToolDrafts) > 0 {
			toolIDs := make([]int64, 0, len(payload.ToolDrafts))
			for _, t := range payload.ToolDrafts {
				t.PluginID = pluginID
				toolIDs = append(toolIDs, t.ID)
			}
			if err := tx.Unscoped().Where("id IN ?", toolIDs).Delete(&model.ToolDraft{}).Error; err != nil {
				return err
			}
			if err := tx.Create(&payload.ToolDrafts).Error; err != nil {
				return err
			}
		}

		if payload.OnlinePlugin != nil {
			online := payload.OnlinePlugin
			online.ID = pluginID
			online.SpaceID = targetSpaceID
			online.DeveloperID = userID
			online.AppID = 0
			if err := tx.Create(online).Error; err != nil {
				return err
			}

			if len(payload.OnlineTools) > 0 {
				onlineToolIDs := make([]int64, 0, len(payload.OnlineTools))
				for _, t := range payload.OnlineTools {
					t.PluginID = pluginID
					onlineToolIDs = append(onlineToolIDs, t.ID)
				}
				if err := tx.Unscoped().Where("id IN ?", onlineToolIDs).Delete(&model.Tool{}).Error; err != nil {
					return err
				}
				if err := tx.Create(&payload.OnlineTools).Error; err != nil {
					return err
				}
			}

			if payload.PluginVersion != nil {
				pv := payload.PluginVersion
				pv.PluginID = pluginID
				pv.SpaceID = targetSpaceID
				pv.DeveloperID = userID
				pv.AppID = 0
				pv.DeletedAt = gorm.DeletedAt{}
				if err := tx.Unscoped().Where("id = ?", pv.ID).Delete(&model.PluginVersion{}).Error; err != nil {
					return err
				}
				if err := tx.Create(pv).Error; err != nil {
					return err
				}
			}

			if len(payload.ToolVersions) > 0 {
				tvIDs := make([]int64, 0, len(payload.ToolVersions))
				for _, tv := range payload.ToolVersions {
					tv.PluginID = pluginID
					tvIDs = append(tvIDs, tv.ID)
				}
				if err := tx.Unscoped().Where("id IN ?", tvIDs).Delete(&model.ToolVersion{}).Error; err != nil {
					return err
				}
				if err := tx.Create(&payload.ToolVersions).Error; err != nil {
					return err
				}
			}
		}

		return nil
	})
	if err != nil {
		return nil, fmt.Errorf("import plugin failed: %w", err)
	}

	return &dto.PluginImportResult{
		Conflict:   false,
		PluginID:   pluginID,
		PluginName: pluginName,
		PluginType: draft.PluginType,
		SpaceID:    targetSpaceID,
		Published:  payload.OnlinePlugin != nil,
		CreatedAt:  draft.CreatedAt,
		UpdatedAt:  draft.UpdatedAt,
	}, nil
}
