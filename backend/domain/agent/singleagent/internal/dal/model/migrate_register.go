package model

import "github.com/coze-dev/coze-studio/backend/infra/orm"

func init() {
	orm.RegisterModels(
		&SingleAgentDraft{},
		&SingleAgentPublish{},
		&SingleAgentVersion{},
	)
}
