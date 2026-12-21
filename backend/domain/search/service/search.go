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
	"encoding/json"
	"sort"
	"strconv"
	"strings"

	"gorm.io/gorm"

	intelCommon "github.com/coze-dev/coze-studio/backend/api/model/app/intelligence/common"
	resCommon "github.com/coze-dev/coze-studio/backend/api/model/resource/common"
	searchModel "github.com/coze-dev/coze-studio/backend/crossdomain/search/model"
	searchEntity "github.com/coze-dev/coze-studio/backend/domain/search/entity"
)

func NewDomainService(_ context.Context, db *gorm.DB) Search {
	return &searchImpl{db: db}
}

type searchImpl struct {
	db *gorm.DB
}

type appDraftRow struct {
	ID        int64  `gorm:"column:id"`
	SpaceID   int64  `gorm:"column:space_id"`
	OwnerID   int64  `gorm:"column:owner_id"`
	Name      string `gorm:"column:name"`
	CreatedAt int64  `gorm:"column:created_at"`
	UpdatedAt int64  `gorm:"column:updated_at"`
}

type singleAgentDraftRow struct {
	AgentID   int64  `gorm:"column:agent_id"`
	SpaceID   int64  `gorm:"column:space_id"`
	CreatorID int64  `gorm:"column:creator_id"`
	Name      string `gorm:"column:name"`
	CreatedAt int64  `gorm:"column:created_at"`
	UpdatedAt int64  `gorm:"column:updated_at"`
}

func (s *searchImpl) SearchProjects(ctx context.Context, req *searchEntity.SearchProjectsRequest) (*searchEntity.SearchProjectsResponse, error) {
	if s.db == nil || req == nil {
		return &searchEntity.SearchProjectsResponse{}, nil
	}
	if req.IsFav {
		return &searchEntity.SearchProjectsResponse{}, nil
	}

	wantProject, wantBot := wantsIntelligenceTypes(req.Types)
	var docs []*searchEntity.ProjectDocument

	if wantProject {
		var apps []appDraftRow
		q := s.db.WithContext(ctx).Table("app_draft").Where("deleted_at IS NULL")
		if req.SpaceID != 0 {
			q = q.Where("space_id = ?", req.SpaceID)
		}
		if req.ProjectID != 0 {
			q = q.Where("id = ?", req.ProjectID)
		}
		if req.OwnerID != 0 {
			q = q.Where("owner_id = ?", req.OwnerID)
		}
		if req.Name != "" {
			q = q.Where("name LIKE ?", "%"+req.Name+"%")
		}
		if err := q.Find(&apps).Error; err != nil {
			return nil, err
		}

		publishedMap, err := s.loadPublishedAppMap(ctx, apps)
		if err != nil {
			return nil, err
		}
		recentlyOpenMap := s.loadRecentlyOpenAppMap(ctx, req.ViewerID, apps)

		for _, a := range apps {
			hasPub := 0
			var pubTime int64
			if ts, ok := publishedMap[a.ID]; ok {
				hasPub = 1
				pubTime = ts
			}
			if req.IsPublished && hasPub == 0 {
				continue
			}
			name := a.Name
			spaceID := a.SpaceID
			ownerID := a.OwnerID
			createdAt := a.CreatedAt
			updatedAt := a.UpdatedAt
			recentlyOpenAt := recentlyOpenMap[a.ID]
			if recentlyOpenAt == 0 {
				recentlyOpenAt = a.UpdatedAt
			}
			if recentlyOpenAt == 0 {
				recentlyOpenAt = a.CreatedAt
			}
			docs = append(docs, &searchEntity.ProjectDocument{
				ID:             a.ID,
				Type:           intelCommon.IntelligenceType_Project,
				Status:         intelCommon.IntelligenceStatus_Using,
				Name:           &name,
				SpaceID:        &spaceID,
				OwnerID:        &ownerID,
				HasPublished:   &hasPub,
				CreateTimeMS:   &createdAt,
				UpdateTimeMS:   &updatedAt,
				PublishTimeMS:  &pubTime,
				RecentlyOpenMS: &recentlyOpenAt,
			})
		}
	}

	wantBot = false
	if wantBot {
		var agents []singleAgentDraftRow
		q := s.db.WithContext(ctx).Table("single_agent_draft").Where("deleted_at IS NULL")
		if req.SpaceID != 0 {
			q = q.Where("space_id = ?", req.SpaceID)
		}
		if req.ProjectID != 0 {
			q = q.Where("agent_id = ?", req.ProjectID)
		}
		if req.OwnerID != 0 {
			q = q.Where("creator_id = ?", req.OwnerID)
		}
		if req.Name != "" {
			q = q.Where("name LIKE ?", "%"+req.Name+"%")
		}
		if err := q.Find(&agents).Error; err != nil {
			return nil, err
		}

		publishedMap, err := s.loadPublishedAgentMap(ctx, agents)
		if err != nil {
			return nil, err
		}

		for _, ag := range agents {
			hasPub := 0
			var pubTime int64
			if ts, ok := publishedMap[ag.AgentID]; ok {
				hasPub = 1
				pubTime = ts
			}
			if req.IsPublished && hasPub == 0 {
				continue
			}
			name := ag.Name
			spaceID := ag.SpaceID
			ownerID := ag.CreatorID
			createdAt := ag.CreatedAt
			updatedAt := ag.UpdatedAt
			docs = append(docs, &searchEntity.ProjectDocument{
				ID:            ag.AgentID,
				Type:          intelCommon.IntelligenceType_Bot,
				Status:        intelCommon.IntelligenceStatus_Using,
				Name:          &name,
				SpaceID:       &spaceID,
				OwnerID:       &ownerID,
				HasPublished:  &hasPub,
				CreateTimeMS:  &createdAt,
				UpdateTimeMS:  &updatedAt,
				PublishTimeMS: &pubTime,
			})
		}
	}

	sort.Slice(docs, func(i, j int) bool {
		vi := projectSortValue(docs[i], req.OrderFiledName)
		vj := projectSortValue(docs[j], req.OrderFiledName)
		if vi == vj {
			if req.OrderAsc {
				return docs[i].ID < docs[j].ID
			}
			return docs[i].ID > docs[j].ID
		}
		if req.OrderAsc {
			return vi < vj
		}
		return vi > vj
	})

	start, end, hasMore, nextCursor := paginateSlice(len(docs), req.Cursor, req.Limit, nil)
	return &searchEntity.SearchProjectsResponse{
		HasMore:    hasMore,
		NextCursor: nextCursor,
		Data:       docs[start:end],
	}, nil
}

func (s *searchImpl) loadPublishedAppMap(ctx context.Context, apps []appDraftRow) (map[int64]int64, error) {
	res := make(map[int64]int64)
	if len(apps) == 0 {
		return res, nil
	}
	ids := make([]int64, 0, len(apps))
	for _, a := range apps {
		ids = append(ids, a.ID)
	}
	type row struct {
		AppID     int64 `gorm:"column:app_id"`
		PublishAt int64 `gorm:"column:publish_at"`
	}
	var rows []row
	if err := s.db.WithContext(ctx).Table("app_release_record").
		Select("app_id, MAX(publish_at) AS publish_at").
		Where("app_id IN ?", ids).
		Group("app_id").
		Find(&rows).Error; err != nil {
		return res, nil
	}
	for _, r := range rows {
		res[r.AppID] = r.PublishAt
	}
	return res, nil
}

func (s *searchImpl) loadRecentlyOpenAppMap(ctx context.Context, viewerID int64, apps []appDraftRow) map[int64]int64 {
	res := make(map[int64]int64)
	if len(apps) == 0 {
		return res
	}
	ids := make([]int64, 0, len(apps))
	for _, a := range apps {
		ids = append(ids, a.ID)
	}
	type row struct {
		AppID          int64 `gorm:"column:app_id"`
		RecentlyOpenAt int64 `gorm:"column:recently_open_at"`
	}
	var rows []row
	q := s.db.WithContext(ctx).Table("app_user")
	if viewerID > 0 {
		q = q.Select("app_id, recently_open_at").Where("user_id = ? AND app_id IN ?", viewerID, ids)
	} else {
		q = q.Select("app_id, MAX(recently_open_at) AS recently_open_at").Where("app_id IN ?", ids).Group("app_id")
	}
	if err := q.Find(&rows).Error; err != nil {
		return res
	}
	for _, r := range rows {
		if r.RecentlyOpenAt > 0 {
			res[r.AppID] = r.RecentlyOpenAt
		}
	}
	return res
}

func (s *searchImpl) loadPublishedAgentMap(ctx context.Context, agents []singleAgentDraftRow) (map[int64]int64, error) {
	res := make(map[int64]int64)
	if len(agents) == 0 {
		return res, nil
	}
	ids := make([]int64, 0, len(agents))
	for _, a := range agents {
		ids = append(ids, a.AgentID)
	}
	type row struct {
		AgentID     int64 `gorm:"column:agent_id"`
		PublishTime int64 `gorm:"column:publish_time"`
	}
	var rows []row
	if err := s.db.WithContext(ctx).Table("single_agent_publish").
		Select("agent_id, MAX(publish_time) AS publish_time").
		Where("agent_id IN ?", ids).
		Group("agent_id").
		Find(&rows).Error; err != nil {
		return res, nil
	}
	for _, r := range rows {
		res[r.AgentID] = r.PublishTime
	}
	return res, nil
}

type workflowMetaRow struct {
	ID            int64  `gorm:"column:id"`
	Name          string `gorm:"column:name"`
	Mode          int32  `gorm:"column:mode"`
	CreatorID     int64  `gorm:"column:creator_id"`
	SpaceID       int64  `gorm:"column:space_id"`
	AppID         *int64 `gorm:"column:app_id"`
	LatestVersion string `gorm:"column:latest_version"`
	CreatedAt     int64  `gorm:"column:created_at"`
	UpdatedAt     int64  `gorm:"column:updated_at"`
}

type pluginDraftRow struct {
	ID          int64  `gorm:"column:id"`
	SpaceID     int64  `gorm:"column:space_id"`
	DeveloperID int64  `gorm:"column:developer_id"`
	AppID       int64  `gorm:"column:app_id"`
	PluginType  int32  `gorm:"column:plugin_type"`
	Manifest    string `gorm:"column:manifest"`
	CreatedAt   int64  `gorm:"column:created_at"`
	UpdatedAt   int64  `gorm:"column:updated_at"`
}

func (s *searchImpl) SearchResources(ctx context.Context, req *searchEntity.SearchResourcesRequest) (*searchEntity.SearchResourcesResponse, error) {
	if s.db == nil || req == nil {
		return &searchEntity.SearchResourcesResponse{}, nil
	}

	wantWorkflow := req.APPID > 0
	var docs []*searchEntity.ResourceDocument

	if wantWorkflow {
		var rows []workflowMetaRow
		q := applyCommonResourceFilters(s.db.WithContext(ctx).Table("workflow_meta").Where("deleted_at IS NULL"), req, "creator_id")
		if req.Name != "" {
			q = q.Where("name LIKE ?", "%"+req.Name+"%")
		}
		if err := q.Find(&rows).Error; err != nil {
			return nil, err
		}
		for _, r := range rows {
			pubStatus := resCommon.PublishStatus_UnPublished
			if r.LatestVersion != "" {
				pubStatus = resCommon.PublishStatus_Published
			}
			name := r.Name
			subType := r.Mode
			ownerID := r.CreatorID
			spaceID := r.SpaceID
			appID := int64(0)
			if r.AppID != nil {
				appID = *r.AppID
			}
			createdAt := r.CreatedAt
			updatedAt := r.UpdatedAt
			docs = append(docs, &searchEntity.ResourceDocument{
				ResID:         r.ID,
				ResType:       resCommon.ResType_Workflow,
				ResSubType:    &subType,
				Name:          &name,
				OwnerID:       &ownerID,
				SpaceID:       &spaceID,
				APPID:         &appID,
				PublishStatus: &pubStatus,
				CreateTimeMS:  &createdAt,
				UpdateTimeMS:  &updatedAt,
			})
		}
	}

	if true {
		var rows []pluginDraftRow
		q := s.db.WithContext(ctx).Table("plugin_draft").Where("deleted_at IS NULL")
		if req.OwnerID != 0 {
			q = q.Where("developer_id = ?", req.OwnerID)
		}
		if req.APPID > 0 {
			q = q.Where("app_id = ?", req.APPID)
		} else {
			q = q.Where("(app_id = 0 OR app_id IS NULL)")
		}
		if req.SpaceID != 0 {
			if req.OwnerID == 0 && req.APPID == 0 {
				q = q.Where("(space_id = ? OR id IN (SELECT id FROM plugin))", req.SpaceID)
			} else {
				q = q.Where("space_id = ?", req.SpaceID)
			}
		}
		if err := q.Find(&rows).Error; err != nil {
			return nil, err
		}
		publishedPluginIDs := make(map[int64]bool, len(rows))
		if len(rows) > 0 {
			ids := make([]int64, 0, len(rows))
			for _, r := range rows {
				ids = append(ids, r.ID)
			}
			var onlineIDs []int64
			if err := s.db.WithContext(ctx).Table("plugin").Where("id IN ?", ids).Pluck("id", &onlineIDs).Error; err != nil {
				return nil, err
			}
			for _, id := range onlineIDs {
				publishedPluginIDs[id] = true
			}
		}
		for _, r := range rows {
			name := extractManifestName(r.Manifest)
			if req.Name != "" && !strings.Contains(strings.ToLower(name), strings.ToLower(req.Name)) {
				continue
			}
			pubStatus := resCommon.PublishStatus_UnPublished
			if publishedPluginIDs[r.ID] {
				pubStatus = resCommon.PublishStatus_Published
			}
			subType := r.PluginType
			ownerID := r.DeveloperID
			spaceID := r.SpaceID
			appID := r.AppID
			createdAt := r.CreatedAt
			updatedAt := r.UpdatedAt
			docs = append(docs, &searchEntity.ResourceDocument{
				ResID:         r.ID,
				ResType:       resCommon.ResType_Plugin,
				ResSubType:    &subType,
				Name:          &name,
				OwnerID:       &ownerID,
				SpaceID:       &spaceID,
				APPID:         &appID,
				PublishStatus: &pubStatus,
				CreateTimeMS:  &createdAt,
				UpdateTimeMS:  &updatedAt,
			})
		}
	}

	sort.Slice(docs, func(i, j int) bool {
		vi := resourceSortValue(docs[i], req.OrderFiledName)
		vj := resourceSortValue(docs[j], req.OrderFiledName)
		if vi == vj {
			if req.OrderAsc {
				return docs[i].ResID < docs[j].ResID
			}
			return docs[i].ResID > docs[j].ResID
		}
		if req.OrderAsc {
			return vi < vj
		}
		return vi > vj
	})

	totalHits := int64(len(docs))
	start, end, hasMore, nextCursor := paginateSlice(len(docs), req.Cursor, req.Limit, req.Page)
	return &searchEntity.SearchResourcesResponse{
		HasMore:    hasMore,
		NextCursor: nextCursor,
		TotalHits:  &totalHits,
		Data:       docs[start:end],
	}, nil
}

func wantsIntelligenceTypes(types []intelCommon.IntelligenceType) (wantProject, wantBot bool) {
	if len(types) == 0 {
		return true, true
	}
	for _, t := range types {
		switch t {
		case intelCommon.IntelligenceType_Project:
			wantProject = true
		case intelCommon.IntelligenceType_Bot:
			wantBot = true
		}
	}
	return wantProject, wantBot
}

func applyCommonResourceFilters(q *gorm.DB, req *searchEntity.SearchResourcesRequest, ownerCol string) *gorm.DB {
	if req.SpaceID != 0 {
		q = q.Where("space_id = ?", req.SpaceID)
	}
	if req.OwnerID != 0 {
		q = q.Where(ownerCol+" = ?", req.OwnerID)
	}
	if req.APPID > 0 {
		q = q.Where("app_id = ?", req.APPID)
	} else {
		q = q.Where("(app_id = 0 OR app_id IS NULL)")
	}
	return q
}

func extractManifestName(manifest string) string {
	if manifest == "" {
		return ""
	}
	var m struct {
		NameForHuman string `json:"name_for_human"`
		NameForModel string `json:"name_for_model"`
	}
	if err := json.Unmarshal([]byte(manifest), &m); err != nil {
		return ""
	}
	if m.NameForHuman != "" {
		return m.NameForHuman
	}
	return m.NameForModel
}

func projectSortValue(doc *searchEntity.ProjectDocument, field string) int64 {
	switch field {
	case searchModel.FieldOfCreateTime:
		return doc.GetCreateTime()
	case searchModel.FieldOfPublishTime:
		return doc.GetPublishTime()
	case searchModel.FieldOfRecentlyOpenTime:
		return doc.GetRecentlyOpenTime()
	default:
		return doc.GetUpdateTime()
	}
}

func resourceSortValue(doc *searchEntity.ResourceDocument, field string) int64 {
	switch field {
	case searchModel.FieldOfCreateTime:
		return doc.GetCreateTime()
	case searchModel.FieldOfPublishTime:
		return doc.GetPublishTime()
	default:
		return doc.GetUpdateTime()
	}
}

func paginateSlice(total int, cursor string, limit int32, page *int32) (start, end int, hasMore bool, nextCursor string) {
	if limit <= 0 {
		limit = 20
	}
	offset := 0
	if page != nil && *page > 0 {
		offset = int(*page-1) * int(limit)
	} else if cursor != "" {
		if parsed, err := strconv.Atoi(cursor); err == nil && parsed > 0 {
			offset = parsed
		}
	}
	if offset >= total {
		return total, total, false, ""
	}
	end = offset + int(limit)
	if end < total {
		hasMore = true
		nextCursor = strconv.Itoa(end)
	} else {
		end = total
	}
	return offset, end, hasMore, nextCursor
}
