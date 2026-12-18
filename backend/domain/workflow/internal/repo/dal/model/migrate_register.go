package model

import "github.com/coze-dev/coze-studio/backend/infra/orm"

func init() {
	orm.RegisterModels(
		&AppConversationTemplateDraft{},
		&AppConversationTemplateOnline{},
		&AppDynamicConversationDraft{},
		&AppDynamicConversationOnline{},
		&AppStaticConversationDraft{},
		&AppStaticConversationOnline{},
		&ChatFlowRoleConfig{},
		&ConnectorWorkflowVersion{},
		&NodeExecution{},
		&WorkflowDraft{},
		&WorkflowExecution{},
		&WorkflowMeta{},
		&WorkflowReference{},
		&WorkflowSnapshot{},
		&WorkflowVersion{},
	)
}
