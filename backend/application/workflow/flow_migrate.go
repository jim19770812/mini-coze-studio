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
	"archive/zip"
	"bytes"
	"context"
	"encoding/csv"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"path"
	"strconv"
	"strings"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"

	"github.com/coze-dev/coze-studio/backend/application/base/ctxutil"
	varEntity "github.com/coze-dev/coze-studio/backend/domain/memory/variables/entity"
)

type ExportFlowsRequest struct {
	AppID       int64    `json:"app_id,string"`
	SpaceID     int64    `json:"space_id,string"`
	WorkflowIDs []string `json:"workflow_ids"`
}

type ExportedWorkflowItem struct {
	ID           string `json:"id"`
	Name         string `json:"name"`
	Description  string `json:"description"`
	IconURI      string `json:"icon_uri"`
	ContentType  int32  `json:"content_type"`
	Mode         int32  `json:"mode"`
	Canvas       string `json:"canvas"`
	InputParams  string `json:"input_params"`
	OutputParams string `json:"output_params"`
}

type ExportFlowsPackage struct {
	Version       string                    `json:"version"`
	SourceAppID   string                    `json:"source_app_id"`
	SourceSpaceID string                    `json:"source_space_id"`
	ExportedAt    string                    `json:"exported_at"`
	Workflows     []*ExportedWorkflowItem   `json:"workflows"`
	AppVariables  []*varEntity.VariableMeta `json:"app_variables,omitempty"`
}

type ImportFlowsRequest struct {
	AppID     int64               `json:"app_id,string"`
	SpaceID   int64               `json:"space_id,string"`
	Overwrite bool                `json:"overwrite"`
	Package   *ExportFlowsPackage `json:"package"`
}

type ImportFlowsResponse struct {
	NeedConfirm   bool     `json:"need_confirm"`
	ConflictNames []string `json:"conflict_names,omitempty"`
	ImportedCount int      `json:"imported_count,omitempty"`
	ImportedNames []string `json:"imported_names,omitempty"`
}

type flowMetaRow struct {
	ID          int64          `gorm:"column:id;primaryKey"`
	Name        string         `gorm:"column:name"`
	Description string         `gorm:"column:description"`
	IconURI     string         `gorm:"column:icon_uri"`
	Status      int32          `gorm:"column:status"`
	ContentType int32          `gorm:"column:content_type"`
	Mode        int32          `gorm:"column:mode"`
	CreatedAt   int64          `gorm:"column:created_at;autoCreateTime:milli"`
	UpdatedAt   int64          `gorm:"column:updated_at;autoUpdateTime:milli"`
	DeletedAt   gorm.DeletedAt `gorm:"column:deleted_at"`
	CreatorID   int64          `gorm:"column:creator_id"`
	AuthorID    int64          `gorm:"column:author_id"`
	SpaceID     int64          `gorm:"column:space_id"`
	UpdaterID   int64          `gorm:"column:updater_id"`
	AppID       int64          `gorm:"column:app_id"`
}

func (flowMetaRow) TableName() string { return "workflow_meta" }

type flowDraftRow struct {
	ID             int64          `gorm:"column:id;primaryKey"`
	Canvas         string         `gorm:"column:canvas"`
	InputParams    string         `gorm:"column:input_params"`
	OutputParams   string         `gorm:"column:output_params"`
	TestRunSuccess bool           `gorm:"column:test_run_success"`
	Modified       bool           `gorm:"column:modified"`
	UpdatedAt      int64          `gorm:"column:updated_at;autoUpdateTime:milli"`
	DeletedAt      gorm.DeletedAt `gorm:"column:deleted_at"`
	CommitID       string         `gorm:"column:commit_id"`
}

func (flowDraftRow) TableName() string { return "workflow_draft" }

type appVarsMetaRow struct {
	ID           int64                    `gorm:"column:id;primaryKey"`
	CreatorID    int64                    `gorm:"column:creator_id"`
	BizType      int32                    `gorm:"column:biz_type"`
	BizID        string                   `gorm:"column:biz_id"`
	VariableList []*varEntity.VariableMeta `gorm:"column:variable_list;serializer:json"`
	CreatedAt    int64                    `gorm:"column:created_at;autoCreateTime:milli"`
	UpdatedAt    int64                    `gorm:"column:updated_at;autoUpdateTime:milli"`
	Version      string                   `gorm:"column:version"`
}

func (appVarsMetaRow) TableName() string { return "variables_meta" }

func (w *ApplicationService) ExportAppFlows(ctx context.Context, req *ExportFlowsRequest) (*ExportFlowsPackage, error) {
	if ctxutil.GetUIDFromCtx(ctx) == nil {
		return nil, errors.New("session required")
	}
	if w.DB == nil {
		return nil, errors.New("database is not initialized")
	}
	if req.AppID <= 0 || len(req.WorkflowIDs) == 0 {
		return nil, errors.New("app_id and workflow_ids are required")
	}

	// Collect selected workflows + recursive sub-workflows + referenced app variables.
	visited := make(map[int64]bool)
	orderedIDs := make([]int64, 0, len(req.WorkflowIDs))
	refVarKeys := make(map[string]bool)

	var collect func(wid int64) error
	collect = func(wid int64) error {
		if visited[wid] {
			return nil
		}
		visited[wid] = true
		orderedIDs = append(orderedIDs, wid)

		var draft flowDraftRow
		if err := w.DB.WithContext(ctx).Where("id = ? AND deleted_at IS NULL", wid).First(&draft).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return nil
			}
			return err
		}
		subIDs, vars := parseCanvasRefs(draft.Canvas)
		for _, vk := range vars {
			refVarKeys[vk] = true
		}
		for _, sid := range subIDs {
			if err := collect(sid); err != nil {
				return err
			}
		}
		return nil
	}

	for _, rawID := range req.WorkflowIDs {
		wid, err := strconv.ParseInt(rawID, 10, 64)
		if err != nil || wid <= 0 {
			return nil, fmt.Errorf("invalid workflow_id: %s", rawID)
		}
		if err := collect(wid); err != nil {
			return nil, err
		}
	}

	var metas []flowMetaRow
	if err := w.DB.WithContext(ctx).Where("id IN ? AND deleted_at IS NULL", orderedIDs).Find(&metas).Error; err != nil {
		return nil, err
	}
	metaByID := make(map[int64]flowMetaRow, len(metas))
	nameCount := make(map[string]int, len(metas))
	for _, m := range metas {
		metaByID[m.ID] = m
		nameCount[m.Name]++
		if nameCount[m.Name] > 1 {
			return nil, fmt.Errorf("导出流程存在同名冲突: %s", m.Name)
		}
	}

	var drafts []flowDraftRow
	if err := w.DB.WithContext(ctx).Where("id IN ? AND deleted_at IS NULL", orderedIDs).Find(&drafts).Error; err != nil {
		return nil, err
	}
	draftByID := make(map[int64]flowDraftRow, len(drafts))
	for _, d := range drafts {
		draftByID[d.ID] = d
	}

	items := make([]*ExportedWorkflowItem, 0, len(orderedIDs))
	for _, wid := range orderedIDs {
		m, ok := metaByID[wid]
		if !ok {
			continue
		}
		d := draftByID[wid]
		items = append(items, &ExportedWorkflowItem{
			ID:           strconv.FormatInt(m.ID, 10),
			Name:         m.Name,
			Description:  m.Description,
			IconURI:      m.IconURI,
			ContentType:  m.ContentType,
			Mode:         m.Mode,
			Canvas:       d.Canvas,
			InputParams:  d.InputParams,
			OutputParams: d.OutputParams,
		})
	}

	var exportedVars []*varEntity.VariableMeta
	if len(refVarKeys) > 0 {
		var varsRow appVarsMetaRow
		err := w.DB.WithContext(ctx).
			Where("biz_type = ? AND biz_id = ? AND version = ''", 2, strconv.FormatInt(req.AppID, 10)).
			First(&varsRow).Error
		if err == nil {
			for _, v := range varsRow.VariableList {
				if v != nil && refVarKeys[v.Keyword] {
					exportedVars = append(exportedVars, v)
				}
			}
		}
	}

	return &ExportFlowsPackage{
		Version:       "1",
		SourceAppID:   strconv.FormatInt(req.AppID, 10),
		SourceSpaceID: strconv.FormatInt(req.SpaceID, 10),
		ExportedAt:    time.Now().Format(time.RFC3339),
		Workflows:     items,
		AppVariables:  exportedVars,
	}, nil
}

func (w *ApplicationService) ExportAppFlowsZip(ctx context.Context, req *ExportFlowsRequest) ([]byte, error) {
	pkg, err := w.ExportAppFlows(ctx, req)
	if err != nil {
		return nil, err
	}
	jsonBytes, err := json.MarshalIndent(pkg, "", "  ")
	if err != nil {
		return nil, err
	}

	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	type wfSummary struct {
		ID   string `json:"id"`
		Name string `json:"name"`
	}
	summaries := make([]wfSummary, 0, len(pkg.Workflows))
	for _, wf := range pkg.Workflows {
		summaries = append(summaries, wfSummary{ID: wf.ID, Name: wf.Name})
	}
	if commentBytes, err := json.Marshal(map[string]any{
		"exported_workflows": summaries,
		"source_app_id":      pkg.SourceAppID,
	}); err == nil {
		_ = zw.SetComment(string(commentBytes))
	}

	fw, err := zw.Create("flows.json")
	if err != nil {
		return nil, err
	}
	if _, err := fw.Write(jsonBytes); err != nil {
		return nil, err
	}
	if err := zw.Close(); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

func ParseImportFlowsFile(fileName string, raw []byte) (*ExportFlowsPackage, error) {
	trimmed := bytes.TrimSpace(raw)
	if len(trimmed) == 0 {
		return nil, errors.New("导入文件为空")
	}

	// Support plain JSON or ZIP archive.
	if trimmed[0] == '{' {
		var pkg ExportFlowsPackage
		if err := json.Unmarshal(trimmed, &pkg); err != nil {
			return nil, fmt.Errorf("解析 JSON 失败: %w", err)
		}
		return &pkg, nil
	}

	zr, err := zip.NewReader(bytes.NewReader(raw), int64(len(raw)))
	if err != nil {
		return nil, fmt.Errorf("解析 ZIP 文件失败: %w", err)
	}

	filesByPath := make(map[string]*zip.File, len(zr.File))
	for _, f := range zr.File {
		if !f.FileInfo().IsDir() {
			filesByPath[f.Name] = f
		}
	}

	if flowsFile, ok := filesByPath["flows.json"]; ok {
		rc, err := flowsFile.Open()
		if err != nil {
			return nil, err
		}
		defer rc.Close()
		b, err := io.ReadAll(rc)
		if err != nil {
			return nil, err
		}
		var pkg ExportFlowsPackage
		if err := json.Unmarshal(b, &pkg); err != nil {
			return nil, fmt.Errorf("解析 flows.json 失败: %w", err)
		}
		return &pkg, nil
	}

	// Fallback: support Python migrate dump ZIP structure (<subdir>/my_workflow_meta.csv + my_workflow_draft.csv).
	return parseLegacyMigrateZip(filesByPath)
}

func readZipFileBytes(f *zip.File) ([]byte, error) {
	rc, err := f.Open()
	if err != nil {
		return nil, err
	}
	defer rc.Close()
	return io.ReadAll(rc)
}

func parseCSVRecords(b []byte) ([]map[string]string, error) {
	r := csv.NewReader(bytes.NewReader(b))
	rows, err := r.ReadAll()
	if err != nil || len(rows) < 2 {
		return nil, err
	}
	headers := rows[0]
	out := make([]map[string]string, 0, len(rows)-1)
	for _, row := range rows[1:] {
		m := make(map[string]string, len(headers))
		for i, h := range headers {
			if i < len(row) {
				m[h] = row[i]
			}
		}
		out = append(out, m)
	}
	return out, nil
}

func parseLegacyMigrateZip(filesByPath map[string]*zip.File) (*ExportFlowsPackage, error) {
	pkg := &ExportFlowsPackage{Version: "1"}
	seenIDs := make(map[string]bool)
	varSeen := make(map[string]bool)

	for name, f := range filesByPath {
		if path.Base(name) != "my_workflow_meta.csv" {
			continue
		}
		dir := path.Dir(name)
		metaBytes, err := readZipFileBytes(f)
		if err != nil {
			return nil, err
		}
		metaRows, err := parseCSVRecords(metaBytes)
		if err != nil {
			return nil, err
		}

		draftMap := make(map[string]map[string]string)
		if df, ok := filesByPath[path.Join(dir, "my_workflow_draft.csv")]; ok {
			if db, err := readZipFileBytes(df); err == nil {
				if draftRows, err := parseCSVRecords(db); err == nil {
					for _, dr := range draftRows {
						draftMap[dr["id"]] = dr
					}
				}
			}
		}

		if sf, ok := filesByPath[path.Join(dir, "my_spaces.json")]; ok && pkg.SourceSpaceID == "" {
			if sb, err := readZipFileBytes(sf); err == nil {
				var spaces []any
				if json.Unmarshal(sb, &spaces) == nil && len(spaces) > 0 {
					pkg.SourceSpaceID = fmt.Sprintf("%v", spaces[0])
				}
			}
		}

		if vf, ok := filesByPath[path.Join(dir, "my_vars.json")]; ok {
			if vb, err := readZipFileBytes(vf); err == nil {
				var vars []*varEntity.VariableMeta
				if json.Unmarshal(vb, &vars) == nil {
					for _, v := range vars {
						if v != nil && !varSeen[v.Keyword] {
							varSeen[v.Keyword] = true
							pkg.AppVariables = append(pkg.AppVariables, v)
						}
					}
				}
			}
		}

		for _, mr := range metaRows {
			id := mr["id"]
			if id == "" || seenIDs[id] {
				continue
			}
			seenIDs[id] = true
			dr := draftMap[id]
			ct, _ := strconv.ParseInt(mr["content_type"], 10, 32)
			md, _ := strconv.ParseInt(mr["mode"], 10, 32)
			pkg.Workflows = append(pkg.Workflows, &ExportedWorkflowItem{
				ID:           id,
				Name:         mr["name"],
				Description:  mr["description"],
				IconURI:      mr["icon_uri"],
				ContentType:  int32(ct),
				Mode:         int32(md),
				Canvas:       dr["canvas"],
				InputParams:  dr["input_params"],
				OutputParams: dr["output_params"],
			})
		}
	}

	if len(pkg.Workflows) == 0 {
		return nil, errors.New("ZIP 包中未找到有效的流程数据（需要 flows.json 或 my_workflow_meta.csv）")
	}
	return pkg, nil
}

func (w *ApplicationService) ImportAppFlows(ctx context.Context, req *ImportFlowsRequest) (*ImportFlowsResponse, error) {
	uid := ctxutil.GetUIDFromCtx(ctx)
	if uid == nil {
		return nil, errors.New("session required")
	}
	if w.DB == nil {
		return nil, errors.New("database is not initialized")
	}
	if req.AppID <= 0 || req.SpaceID <= 0 || req.Package == nil || len(req.Package.Workflows) == 0 {
		return nil, errors.New("无效的导入数据：未包含任何流程")
	}

	var existingMetas []flowMetaRow
	if err := w.DB.WithContext(ctx).
		Where("app_id = ? AND deleted_at IS NULL", req.AppID).
		Find(&existingMetas).Error; err != nil {
		return nil, err
	}
	existingByName := make(map[string]int64, len(existingMetas))
	for _, m := range existingMetas {
		existingByName[m.Name] = m.ID
	}

	var conflictNames []string
	var conflictIDs []int64
	for _, item := range req.Package.Workflows {
		if item.Name == "" || item.Canvas == "" {
			return nil, errors.New("导入文件格式非法：流程缺少 name 或 canvas")
		}
		if eid, ok := existingByName[item.Name]; ok {
			conflictNames = append(conflictNames, item.Name)
			conflictIDs = append(conflictIDs, eid)
		}
	}

	if len(conflictNames) > 0 && !req.Overwrite {
		return &ImportFlowsResponse{
			NeedConfirm:   true,
			ConflictNames: conflictNames,
		}, nil
	}

	idMap := make(map[string]string, len(req.Package.Workflows))
	newIDs := make([]int64, len(req.Package.Workflows))
	for i, item := range req.Package.Workflows {
		newID, err := w.IDGenerator.GenID(ctx)
		if err != nil {
			return nil, err
		}
		newIDs[i] = newID
		if item.ID != "" {
			idMap[item.ID] = strconv.FormatInt(newID, 10)
		}
	}

	targetSpaceStr := strconv.FormatInt(req.SpaceID, 10)
	importedNames := make([]string, 0, len(req.Package.Workflows))

	err := w.DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if len(conflictIDs) > 0 && req.Overwrite {
			now := gorm.DeletedAt{Time: time.Now(), Valid: true}
			if err := tx.Model(&flowMetaRow{}).Where("id IN ?", conflictIDs).Update("deleted_at", now).Error; err != nil {
				return err
			}
			if err := tx.Model(&flowDraftRow{}).Where("id IN ?", conflictIDs).Update("deleted_at", now).Error; err != nil {
				return err
			}
		}

		for i, item := range req.Package.Workflows {
			newID := newIDs[i]
			iconURI := item.IconURI
			if iconURI == "" {
				iconURI = "default_icon/default_workflow_icon.png"
			}
			canvas := item.Canvas
			if req.Package.SourceSpaceID != "" {
				canvas = strings.ReplaceAll(canvas, req.Package.SourceSpaceID, targetSpaceStr)
			}
			for oldID, mappedID := range idMap {
				canvas = strings.ReplaceAll(canvas, oldID, mappedID)
			}

			meta := &flowMetaRow{
				ID:          newID,
				Name:        item.Name,
				Description: item.Description,
				IconURI:     iconURI,
				Status:      0,
				ContentType: item.ContentType,
				Mode:        item.Mode,
				CreatorID:   *uid,
				AuthorID:    *uid,
				SpaceID:     req.SpaceID,
				UpdaterID:   *uid,
				AppID:       req.AppID,
			}
			if err := tx.Create(meta).Error; err != nil {
				return err
			}

			draft := &flowDraftRow{
				ID:             newID,
				Canvas:         canvas,
				InputParams:    item.InputParams,
				OutputParams:   item.OutputParams,
				TestRunSuccess: false,
				Modified:       true,
				CommitID:       uuid.NewString(),
			}
			if err := tx.Create(draft).Error; err != nil {
				return err
			}
			importedNames = append(importedNames, item.Name)
		}

		if len(req.Package.AppVariables) > 0 {
			appIDStr := strconv.FormatInt(req.AppID, 10)
			var varsRow appVarsMetaRow
			findErr := tx.Where("biz_type = ? AND biz_id = ? AND version = ''", 2, appIDStr).First(&varsRow).Error
			if errors.Is(findErr, gorm.ErrRecordNotFound) {
				varID, gErr := w.IDGenerator.GenID(ctx)
				if gErr != nil {
					return gErr
				}
				newVars := &appVarsMetaRow{
					ID:           varID,
					CreatorID:    *uid,
					BizType:      2,
					BizID:        appIDStr,
					VariableList: req.Package.AppVariables,
				}
				if err := tx.Create(newVars).Error; err != nil {
					return err
				}
			} else if findErr != nil {
				return findErr
			} else {
				idxMap := make(map[string]int, len(varsRow.VariableList))
				for idx, v := range varsRow.VariableList {
					if v != nil {
						idxMap[v.Keyword] = idx
					}
				}
				for _, incoming := range req.Package.AppVariables {
					if incoming == nil {
						continue
					}
					if idx, ok := idxMap[incoming.Keyword]; ok {
						varsRow.VariableList[idx] = incoming
					} else {
						varsRow.VariableList = append(varsRow.VariableList, incoming)
					}
				}
				if err := tx.Model(&appVarsMetaRow{}).
					Where("id = ?", varsRow.ID).
					Update("variable_list", varsRow.VariableList).Error; err != nil {
					return err
				}
			}
		}

		return nil
	})
	if err != nil {
		return nil, err
	}

	return &ImportFlowsResponse{
		NeedConfirm:   false,
		ImportedCount: len(importedNames),
		ImportedNames: importedNames,
	}, nil
}

func parseCanvasRefs(canvasStr string) (subFlowIDs []int64, varKeywords []string) {
	if canvasStr == "" {
		return nil, nil
	}
	var canvas struct {
		Nodes []json.RawMessage `json:"nodes"`
	}
	if err := json.Unmarshal([]byte(canvasStr), &canvas); err != nil {
		return nil, nil
	}
	for _, rawNode := range canvas.Nodes {
		sids, vks := parseNodeRefs(rawNode)
		subFlowIDs = append(subFlowIDs, sids...)
		varKeywords = append(varKeywords, vks...)
	}
	return subFlowIDs, varKeywords
}

func parseNodeRefs(rawNode json.RawMessage) (subFlowIDs []int64, varKeywords []string) {
	var node struct {
		Type any `json:"type"`
		Data struct {
			Inputs map[string]any `json:"inputs"`
		} `json:"data"`
		Blocks []json.RawMessage `json:"blocks"`
	}
	if err := json.Unmarshal(rawNode, &node); err != nil {
		return nil, nil
	}

	if fmt.Sprintf("%v", node.Type) == "9" && node.Data.Inputs != nil {
		if rawID, ok := node.Data.Inputs["workflowId"]; ok {
			if wid, err := strconv.ParseInt(fmt.Sprintf("%v", rawID), 10, 64); err == nil && wid > 0 {
				subFlowIDs = append(subFlowIDs, wid)
			}
		}
	} else if node.Data.Inputs != nil {
		varKeywords = append(varKeywords, collectAppVarKeywords(node.Data.Inputs)...)
	}

	for _, blk := range node.Blocks {
		sids, vks := parseNodeRefs(blk)
		subFlowIDs = append(subFlowIDs, sids...)
		varKeywords = append(varKeywords, vks...)
	}
	return subFlowIDs, varKeywords
}

func collectAppVarKeywords(inputs map[string]any) []string {
	var keywords []string
	extractFromVal := func(val any) {
		m, ok := val.(map[string]any)
		if !ok {
			return
		}
		if m["type"] != "ref" {
			return
		}
		content, ok := m["content"].(map[string]any)
		if !ok || content["source"] != "global_variable_app" {
			return
		}
		if pathSlice, ok := content["path"].([]any); ok && len(pathSlice) > 0 {
			if kw, ok := pathSlice[0].(string); ok && kw != "" {
				keywords = append(keywords, kw)
			}
		}
	}
	for _, key := range []string{"parameters", "inputParameters", "variableParameters"} {
		arr, ok := inputs[key].([]any)
		if !ok {
			continue
		}
		for _, elem := range arr {
			item, ok := elem.(map[string]any)
			if !ok {
				continue
			}
			if inp, ok := item["input"].(map[string]any); ok {
				extractFromVal(inp["value"])
			}
			if right, ok := item["right"].(map[string]any); ok {
				extractFromVal(right["value"])
			}
		}
	}
	return keywords
}
