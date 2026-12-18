package model

import "github.com/coze-dev/coze-studio/backend/infra/orm"

func init() {
	orm.RegisterModels(
		&AgentToolDraft{},
		&AgentToolVersion{},
		&Plugin{},
		&PluginDraft{},
		&PluginOauthAuth{},
		&PluginVersion{},
		&Tool{},
		&ToolDraft{},
		&ToolVersion{},
	)
}
