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

import {
  workflowApi,
  StandardNodeType,
} from '@coze-workflow/base';

interface GetRelatedInfoOptions {
  workflowId: string;
  spaceId: string;
}

export const getRelatedInfo = async (options: GetRelatedInfoOptions) => {
  const { workflowId, spaceId } = options;
  const { data: nodeTypes } = await workflowApi.QueryWorkflowNodeTypes({
    workflow_id: workflowId,
    space_id: spaceId,
  });
  const flowTypeList = nodeTypes?.node_types ?? [];
  const subFlowTypeList = nodeTypes?.sub_workflow_node_types ?? [];
  const sumTypeList = [
    ...flowTypeList,
    ...subFlowTypeList,
  ] as StandardNodeType[];

  const flowPropsList = nodeTypes?.nodes_properties ?? [];
  const subFlowPropsList = nodeTypes?.sub_workflow_nodes_properties ?? [];
  const sumPropsList = [...flowPropsList, ...subFlowPropsList];

  const hasVariableNode = sumTypeList.includes(StandardNodeType.Variable);
  const hasLTMNode = sumTypeList.includes(StandardNodeType.LTM);
  const hasNodeUseGlobalVariable = !!sumPropsList.find(
    item => item.is_ref_global_variable,
  );

  const hasSubFlowNode = subFlowTypeList.some(it =>
    [StandardNodeType.SubWorkflow].includes(it as StandardNodeType),
  );

  const isNeedBot =
    hasNodeUseGlobalVariable ||
    hasVariableNode ||
    hasLTMNode ||
    hasSubFlowNode;

  const isNeedConversation = false;

  return {
    isNeedBot,
    isNeedConversation,
    hasVariableNode,
    hasNodeUseGlobalVariable,
    hasLTMNode,
    disableBot: false,
    disableBotTooltip: '',
    disableProject: hasLTMNode,
    disableProjectTooltip: '',
  };
};
