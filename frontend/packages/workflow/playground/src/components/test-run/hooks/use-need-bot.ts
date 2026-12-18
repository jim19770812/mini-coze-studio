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

import { get } from 'lodash-es';
import { type FlowNodeEntity } from '@flowgram-adapter/free-layout-editor';
import {
  useService,
  WorkflowDocument,
} from '@flowgram-adapter/free-layout-editor';
import { WorkflowNodeRefVariablesData } from '@coze-workflow/variable';
import { WorkflowNodeData } from '@coze-workflow/nodes';
import {
  StandardNodeType,
  WorkflowMode,
  ValueExpression,
  CONVERSATION_NAME,
} from '@coze-workflow/base';

import { TestFormType } from '../constants';
import {
  useGetWorkflowMode,
  useWorkflowOperation,
  useGlobalState,
} from '../../../hooks';

function checkNodeIsChatflow(node: FlowNodeEntity) {
  const nodeData = node.getData<WorkflowNodeData>(WorkflowNodeData);
  const subWorkflowDetail =
    nodeData?.getNodeData<StandardNodeType.SubWorkflow>();

  const nodeIsChatflow = subWorkflowDetail?.flow_mode === WorkflowMode.ChatFlow;
  return nodeIsChatflow;
}

function checkHasConversationNameRef(workflowJson: NodeData) {
  const conversationNameItem = (
    get(workflowJson, 'data.inputs.inputParameters') || []
  ).find(v => v?.name === CONVERSATION_NAME);

  const isConversationNameRef = conversationNameItem
    ? ValueExpression.isRef(conversationNameItem?.input?.value)
    : false;

  return isConversationNameRef;
}

// eslint-disable-next-line @typescript-eslint/no-explicit-any
type NodeData = any;

// eslint-disable-next-line max-lines-per-function
const useNeedBot = () => {
  const operation = useWorkflowOperation();
  const workflowDocument = useService<WorkflowDocument>(WorkflowDocument);
  const { isSceneFlow, isChatflow } = useGetWorkflowMode();
  const globalState = useGlobalState();

  // eslint-disable-next-line complexity
  const isNeedBot = async () => {
    const nodeTypes = await operation.queryNodeType();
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

    const hasSubFlowNode = subFlowTypeList.some(it =>
      [StandardNodeType.SubWorkflow].includes(it as StandardNodeType),
    );

    const needBot =
      hasVariableNode ||
      hasLTMNode ||
      hasSubFlowNode;

    const needConversation = false;

    if (isSceneFlow) {
      return {
        needBot: false,
        needConversation: false,
        hasVariableNode,
        hasNodeUseGlobalVariable: false,
        hasLTMNode,
        isChatflow: globalState.isChatflow,
      };
    }

    return {
      needBot,
      needConversation,
      hasVariableNode,
      hasNodeUseGlobalVariable: false,
      hasLTMNode,
      isChatflow: globalState.isChatflow,
    };
  };

  /** Part of the calculation form requires a bot environment */
  // eslint-disable-next-line complexity -- refactor later
  const queryNeedBot = async (
    testFormType: TestFormType,
    node: FlowNodeEntity,
  ) => {
    let isNeedBotEnv = {
      needBot: false,
      needConversation: false,
      hasVariableNode: false,
      hasLTMNode: false,
      isChatflow: globalState.isChatflow,
    };

    if (isSceneFlow) {
      return isNeedBotEnv;
    }

    const nodeType = node.flowNodeType as StandardNodeType;
    const workflowJson = await workflowDocument.toNodeJSON(node);
    const nodeIsChatflow = checkNodeIsChatflow(node);
    const isConversationNameRef = checkHasConversationNameRef(workflowJson);

    // If it is a project, it is not necessary to display the selection agent/application, but to further determine whether the session node needs to be displayed.
    if (globalState.projectId) {
      const isSubworkflow = nodeType === StandardNodeType.SubWorkflow;

      isNeedBotEnv.needConversation =
        (isSubworkflow && nodeIsChatflow && isConversationNameRef);

      return isNeedBotEnv;
    }

    if (testFormType === TestFormType.Single) {
      if (nodeType === StandardNodeType.Variable) {
        isNeedBotEnv.needBot = true;
        isNeedBotEnv.hasVariableNode = true;
      } else if (nodeType === StandardNodeType.LTM) {
        isNeedBotEnv.needBot = true;
        isNeedBotEnv.hasLTMNode = true;
      } else if (nodeType === StandardNodeType.SubWorkflow) {
        isNeedBotEnv = await isNeedBot();

        if (nodeIsChatflow) {
          isNeedBotEnv.needBot = !globalState.projectId;
          isNeedBotEnv.needConversation = isConversationNameRef;
        }
      } else if (
        [StandardNodeType.Loop, StandardNodeType.Batch].includes(nodeType)
      ) {
        isNeedBotEnv = await isNeedBot();
      } else if (node.getData(WorkflowNodeRefVariablesData).hasGlobalRef) {
        isNeedBotEnv.needBot = true;
      }
    } else {
      if (globalState.isChatflow) {
        isNeedBotEnv = await isNeedBot();

        isNeedBotEnv.needBot = true;
        isNeedBotEnv.needConversation = false;
      } else {
        isNeedBotEnv = await isNeedBot();
        isNeedBotEnv.needConversation = false;
      }
    }

    return isNeedBotEnv;
  };

  return { queryNeedBot };
};

export { useNeedBot };
