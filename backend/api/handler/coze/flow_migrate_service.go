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

package coze

import (
	"context"
	"fmt"
	"io"
	"strconv"
	"strings"

	"github.com/cloudwego/hertz/pkg/app"
	"github.com/cloudwego/hertz/pkg/protocol/consts"

	"github.com/coze-dev/coze-studio/backend/application/workflow"
)

// ExportAppFlows exports selected workflows (and their sub-workflows/app variables) as a ZIP archive.
// @router /api/workflow_api/export_app_flows [POST]
func ExportAppFlows(ctx context.Context, c *app.RequestContext) {
	var req workflow.ExportFlowsRequest
	if err := c.BindAndValidate(&req); err != nil {
		invalidParamRequestResponse(c, err.Error())
		return
	}
	zipBytes, err := workflow.SVC.ExportAppFlowsZip(ctx, &req)
	if err != nil {
		internalServerErrorResponse(ctx, c, err)
		return
	}
	fileName := fmt.Sprintf("coze_flows_%d.zip", req.AppID)
	c.Header("Content-Type", "application/zip")
	c.Header("Content-Disposition", fmt.Sprintf("attachment; filename=%q", fileName))
	c.Data(consts.StatusOK, "application/zip", zipBytes)
}

// ImportAppFlows imports workflows from a ZIP or JSON file into the target app.
// @router /api/workflow_api/import_app_flows [POST]
func ImportAppFlows(ctx context.Context, c *app.RequestContext) {
	contentType := string(c.ContentType())
	if strings.Contains(contentType, "multipart/form-data") {
		appID, err := strconv.ParseInt(string(c.FormValue("app_id")), 10, 64)
		if err != nil || appID <= 0 {
			invalidParamRequestResponse(c, "app_id is invalid")
			return
		}
		spaceID, err := strconv.ParseInt(string(c.FormValue("space_id")), 10, 64)
		if err != nil || spaceID <= 0 {
			invalidParamRequestResponse(c, "space_id is invalid")
			return
		}
		overwrite := strings.EqualFold(string(c.FormValue("overwrite")), "true")
		fh, err := c.FormFile("file")
		if err != nil || fh == nil {
			invalidParamRequestResponse(c, "file is required")
			return
		}
		f, err := fh.Open()
		if err != nil {
			internalServerErrorResponse(ctx, c, err)
			return
		}
		defer f.Close()
		raw, err := io.ReadAll(f)
		if err != nil {
			internalServerErrorResponse(ctx, c, err)
			return
		}
		pkg, err := workflow.ParseImportFlowsFile(fh.Filename, raw)
		if err != nil {
			invalidParamRequestResponse(c, err.Error())
			return
		}
		resp, err := workflow.SVC.ImportAppFlows(ctx, &workflow.ImportFlowsRequest{
			AppID:     appID,
			SpaceID:   spaceID,
			Overwrite: overwrite,
			Package:   pkg,
		})
		if err != nil {
			internalServerErrorResponse(ctx, c, err)
			return
		}
		c.JSON(consts.StatusOK, map[string]any{
			"code": 0,
			"msg":  "success",
			"data": resp,
		})
		return
	}

	var req workflow.ImportFlowsRequest
	if err := c.BindAndValidate(&req); err != nil {
		invalidParamRequestResponse(c, err.Error())
		return
	}
	resp, err := workflow.SVC.ImportAppFlows(ctx, &req)
	if err != nil {
		internalServerErrorResponse(ctx, c, err)
		return
	}
	c.JSON(consts.StatusOK, map[string]any{
		"code": 0,
		"msg":  "success",
		"data": resp,
	})
}
