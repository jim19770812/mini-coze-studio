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
	"strconv"

	"github.com/cloudwego/hertz/pkg/app"
	"github.com/cloudwego/hertz/pkg/protocol/consts"

	appservice "github.com/coze-dev/coze-studio/backend/application/app"
)

func okJSON(c *app.RequestContext, data any) {
	c.JSON(consts.StatusOK, map[string]any{
		"code": 0,
		"msg":  "success",
		"data": data,
	})
}

// GetAppMembers returns app members and whether caller is admin.
// @router /api/app_api/members [GET]
func GetAppMembers(ctx context.Context, c *app.RequestContext) {
	appID, err := strconv.ParseInt(c.Query("app_id"), 10, 64)
	if err != nil || appID <= 0 {
		invalidParamRequestResponse(c, "app_id is invalid")
		return
	}
	data, err := appservice.APPApplicationSVC.GetAppMembers(ctx, appID)
	if err != nil {
		internalServerErrorResponse(ctx, c, err)
		return
	}
	okJSON(c, data)
}

// GetCandidateUsers returns platform users for selection when adding app members.
// @router /api/app_api/candidate_users [GET]
func GetCandidateUsers(ctx context.Context, c *app.RequestContext) {
	appID, err := strconv.ParseInt(c.Query("app_id"), 10, 64)
	if err != nil || appID <= 0 {
		invalidParamRequestResponse(c, "app_id is invalid")
		return
	}
	keyword := c.Query("keyword")
	users, err := appservice.APPApplicationSVC.GetCandidateUsers(ctx, appID, keyword)
	if err != nil {
		internalServerErrorResponse(ctx, c, err)
		return
	}
	okJSON(c, map[string]any{
		"users": users,
	})
}

// AddAppMembers adds users to an app (admin only).
// @router /api/app_api/members/add [POST]
func AddAppMembers(ctx context.Context, c *app.RequestContext) {
	var req struct {
		AppID   string   `json:"app_id"`
		UserIDs []string `json:"user_ids"`
	}
	if err := c.BindAndValidate(&req); err != nil {
		invalidParamRequestResponse(c, err.Error())
		return
	}
	appID, err := strconv.ParseInt(req.AppID, 10, 64)
	if err != nil || appID <= 0 {
		invalidParamRequestResponse(c, "app_id is invalid")
		return
	}
	uids := make([]int64, 0, len(req.UserIDs))
	for _, s := range req.UserIDs {
		if id, err := strconv.ParseInt(s, 10, 64); err == nil && id > 0 {
			uids = append(uids, id)
		}
	}
	if err := appservice.APPApplicationSVC.AddAppMembers(ctx, appID, uids); err != nil {
		internalServerErrorResponse(ctx, c, err)
		return
	}
	okJSON(c, map[string]any{"success": true})
}

// RemoveAppMember removes a non-admin member from an app (admin only).
// @router /api/app_api/members/remove [POST]
func RemoveAppMember(ctx context.Context, c *app.RequestContext) {
	var req struct {
		AppID  string `json:"app_id"`
		UserID string `json:"user_id"`
	}
	if err := c.BindAndValidate(&req); err != nil {
		invalidParamRequestResponse(c, err.Error())
		return
	}
	appID, err := strconv.ParseInt(req.AppID, 10, 64)
	if err != nil || appID <= 0 {
		invalidParamRequestResponse(c, "app_id is invalid")
		return
	}
	userID, err := strconv.ParseInt(req.UserID, 10, 64)
	if err != nil || userID <= 0 {
		invalidParamRequestResponse(c, "user_id is invalid")
		return
	}
	if err := appservice.APPApplicationSVC.RemoveAppMember(ctx, appID, userID); err != nil {
		internalServerErrorResponse(ctx, c, err)
		return
	}
	okJSON(c, map[string]any{"success": true})
}

// PollAppCollaboration returns app members, workflow locks, and collab settings.
// @router /api/app_api/collab/poll [GET]
func PollAppCollaboration(ctx context.Context, c *app.RequestContext) {
	appID, err := strconv.ParseInt(c.Query("app_id"), 10, 64)
	if err != nil || appID <= 0 {
		invalidParamRequestResponse(c, "app_id is invalid")
		return
	}
	data, err := appservice.APPApplicationSVC.PollAppCollaboration(ctx, appID)
	if err != nil {
		internalServerErrorResponse(ctx, c, err)
		return
	}
	okJSON(c, data)
}

// AcquireWorkflowLock acquires or renews the Redis SETNX lock for a workflow.
// @router /api/app_api/workflow_lock/acquire [POST]
func AcquireWorkflowLock(ctx context.Context, c *app.RequestContext) {
	var req struct {
		AppID      string `json:"app_id"`
		WorkflowID string `json:"workflow_id"`
	}
	if err := c.BindAndValidate(&req); err != nil {
		invalidParamRequestResponse(c, err.Error())
		return
	}
	appID, err := strconv.ParseInt(req.AppID, 10, 64)
	if err != nil || appID <= 0 {
		invalidParamRequestResponse(c, "app_id is invalid")
		return
	}
	workflowID, err := strconv.ParseInt(req.WorkflowID, 10, 64)
	if err != nil || workflowID <= 0 {
		invalidParamRequestResponse(c, "workflow_id is invalid")
		return
	}
	data, err := appservice.APPApplicationSVC.AcquireOrRenewWorkflowLock(ctx, appID, workflowID)
	if err != nil {
		internalServerErrorResponse(ctx, c, err)
		return
	}
	okJSON(c, data)
}

// ReleaseWorkflowLock releases the Redis lock if held by the caller.
// @router /api/app_api/workflow_lock/release [POST]
func ReleaseWorkflowLock(ctx context.Context, c *app.RequestContext) {
	var req struct {
		AppID      string `json:"app_id"`
		WorkflowID string `json:"workflow_id"`
	}
	if err := c.BindAndValidate(&req); err != nil {
		invalidParamRequestResponse(c, err.Error())
		return
	}
	appID, err := strconv.ParseInt(req.AppID, 10, 64)
	if err != nil || appID <= 0 {
		invalidParamRequestResponse(c, "app_id is invalid")
		return
	}
	workflowID, err := strconv.ParseInt(req.WorkflowID, 10, 64)
	if err != nil || workflowID <= 0 {
		invalidParamRequestResponse(c, "workflow_id is invalid")
		return
	}
	if err := appservice.APPApplicationSVC.ReleaseWorkflowLock(ctx, appID, workflowID); err != nil {
		internalServerErrorResponse(ctx, c, err)
		return
	}
	okJSON(c, map[string]any{"success": true})
}
