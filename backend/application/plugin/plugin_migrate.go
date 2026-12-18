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

package plugin

import (
	"context"
	"time"

	resCommon "github.com/coze-dev/coze-studio/backend/api/model/resource/common"
	"github.com/coze-dev/coze-studio/backend/application/base/ctxutil"
	"github.com/coze-dev/coze-studio/backend/domain/plugin/dto"
	searchEntity "github.com/coze-dev/coze-studio/backend/domain/search/entity"
	"github.com/coze-dev/coze-studio/backend/pkg/errorx"
	"github.com/coze-dev/coze-studio/backend/pkg/lang/ptr"
)

func (p *PluginApplicationService) ExportPlugin(ctx context.Context, pluginID int64) (string, []byte, error) {
	return p.DomainSVC.ExportPluginZip(ctx, pluginID)
}

func (p *PluginApplicationService) ImportPlugin(ctx context.Context, spaceID int64, zipBytes []byte, overwrite bool) (*dto.PluginImportResult, error) {
	uid := ctxutil.MustGetUIDFromCtx(ctx)
	res, err := p.DomainSVC.ImportPluginZip(ctx, spaceID, uid, zipBytes, overwrite)
	if err != nil {
		return nil, err
	}
	if res.Conflict {
		return res, nil
	}

	now := time.Now().UnixMilli()
	publishStatus := resCommon.PublishStatus_UnPublished
	var publishTimeMS *int64
	if res.Published {
		publishStatus = resCommon.PublishStatus_Published
		publishTimeMS = ptr.Of(now)
	}

	opType := searchEntity.Created
	if overwrite {
		opType = searchEntity.Updated
	}

	resDoc := &searchEntity.ResourceDocument{
		ResType:       resCommon.ResType_Plugin,
		ResSubType:    ptr.Of(res.PluginType),
		ResID:         res.PluginID,
		Name:          ptr.Of(res.PluginName),
		SpaceID:       ptr.Of(res.SpaceID),
		APPID:         ptr.Of(int64(0)),
		OwnerID:       ptr.Of(uid),
		PublishStatus: ptr.Of(publishStatus),
		PublishTimeMS: publishTimeMS,
		CreateTimeMS:  ptr.Of(res.CreatedAt),
		UpdateTimeMS:  ptr.Of(now),
	}

	if err := p.eventbus.PublishResources(ctx, &searchEntity.ResourceDomainEvent{
		OpType:   opType,
		Resource: resDoc,
	}); err != nil {
		return nil, errorx.Wrapf(err, "publish imported plugin resource '%d' failed", res.PluginID)
	}

	return res, nil
}
