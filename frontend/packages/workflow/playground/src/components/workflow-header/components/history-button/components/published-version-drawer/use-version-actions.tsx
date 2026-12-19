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

/* eslint-disable @coze-arch/no-deep-relative-import */
import React, { useCallback, useState } from 'react';

import {
  useService,
  type WorkflowJSON,
} from '@flowgram-adapter/free-layout-editor';
import { Input, Modal, Toast, Typography } from '@coze-arch/coze-design';

import { getWorkflowUrl } from '../../../../../../utils/get-workflow-url';
import {
  WorkflowRunService,
  WorkflowSaveService,
} from '../../../../../../services';
import {
  useFloatLayoutService,
  useGlobalState,
} from '../../../../../../hooks';
import {
  extractErrorMessage,
  getPublishedVersionDetail,
  revertToPublishedVersion,
  saveAsWorkflowFromVersion,
} from './api';

export interface VersionActionTarget {
  versionId: string;
  version: string;
  versionDescription?: string;
  creatorName?: string;
  createdAt: number;
}

const MAX_WORKFLOW_NAME_LEN = 100;

export function useVersionActions() {
  const globalState = useGlobalState();
  const saveService = useService<WorkflowSaveService>(WorkflowSaveService);
  const runService = useService<WorkflowRunService>(WorkflowRunService);
  const floatLayoutService = useFloatLayoutService();

  const [previewLoadingId, setPreviewLoadingId] = useState<string | null>(null);
  const [exitingPreview, setExitingPreview] = useState(false);

  // Save-as modal state
  const [saveAsTarget, setSaveAsTarget] = useState<VersionActionTarget | null>(
    null,
  );
  const [saveAsName, setSaveAsName] = useState('');
  const [saveAsError, setSaveAsError] = useState('');
  const [saveAsSubmitting, setSaveAsSubmitting] = useState(false);

  const previewVersion = useCallback(
    async (target: VersionActionTarget) => {
      if (!globalState.spaceId || !globalState.workflowId) {
        return;
      }
      setPreviewLoadingId(target.versionId);
      try {
        const detail = await getPublishedVersionDetail(
          globalState.spaceId,
          globalState.workflowId,
          target.versionId,
        );
        if (!detail?.schema) {
          Toast.error({
            content: '该历史版本的画布数据为空，无法预览',
            showClose: false,
          });
          return;
        }
        const parsedSchema = JSON.parse(detail.schema) as WorkflowJSON;
        runService.clearTestRun();
        floatLayoutService.closeAll();
        await saveService.enterVersionPreview(parsedSchema, {
          versionId: target.versionId,
          version: target.version,
          versionDescription:
            detail.version_description || target.versionDescription || '',
          creatorName: target.creatorName || '',
          createdAt: detail.created_at || target.createdAt,
        });
      } catch (err) {
        Toast.error({
          content: extractErrorMessage(err, '加载历史版本失败'),
          showClose: false,
        });
      } finally {
        setPreviewLoadingId(null);
      }
    },
    [
      floatLayoutService,
      globalState.spaceId,
      globalState.workflowId,
      runService,
      saveService,
    ],
  );

  const exitPreview = useCallback(async () => {
    setExitingPreview(true);
    try {
      runService.clearTestRun();
      floatLayoutService.closeAll();
      await saveService.exitVersionPreview();
    } catch (err) {
      Toast.error({
        content: extractErrorMessage(err, '退出预览失败，请刷新页面重试'),
        showClose: false,
      });
    } finally {
      setExitingPreview(false);
    }
  }, [floatLayoutService, runService, saveService]);

  const confirmRevertVersion = useCallback(
    (target: VersionActionTarget) => {
      Modal.warning({
        title: `确认恢复到版本 ${target.version}？`,
        content: (
          <div className="text-[13px] leading-5 text-[#1D1C2399]">
            <div>
              恢复后将使用发布版本{' '}
              <span className="font-medium text-[#1D1C23]">
                {target.version}
              </span>{' '}
              的画布内容覆盖当前草稿。
            </div>
            <div className="mt-2">
              当前未发布的草稿修改将被覆盖且无法通过撤销找回；所有已发布历史版本均不受影响。
            </div>
          </div>
        ),
        okText: '确认恢复',
        cancelText: '取消',
        onOk: async () => {
          try {
            await revertToPublishedVersion(
              globalState.spaceId,
              globalState.workflowId,
              target.versionId,
            );
            globalState.updateConfig({ versionHistoryDrawerVisible: false });
            runService.clearTestRun();
            floatLayoutService.closeAll();
            await saveService.exitVersionPreview();
            Toast.success({
              content: `已将当前草稿恢复至版本 ${target.version}`,
              showClose: false,
            });
          } catch (err) {
            Toast.error({
              content: extractErrorMessage(err, '恢复版本失败'),
              showClose: false,
            });
            throw err;
          }
        },
      });
    },
    [floatLayoutService, globalState, runService, saveService],
  );

  const openSaveAsModal = useCallback(
    (target: VersionActionTarget) => {
      const baseName = (globalState.info?.name || 'workflow').trim();
      const defaultName = `${baseName}_${target.version}`.slice(
        0,
        MAX_WORKFLOW_NAME_LEN,
      );
      setSaveAsTarget(target);
      setSaveAsName(defaultName);
      setSaveAsError('');
    },
    [globalState.info?.name],
  );

  const closeSaveAsModal = useCallback(() => {
    if (saveAsSubmitting) {
      return;
    }
    setSaveAsTarget(null);
    setSaveAsError('');
  }, [saveAsSubmitting]);

  const handleSaveAsConfirm = useCallback(async () => {
    if (!saveAsTarget) {
      return;
    }
    const trimmedName = saveAsName.trim();
    if (!trimmedName) {
      setSaveAsError('请输入新流程名称');
      return;
    }
    if (trimmedName.length > MAX_WORKFLOW_NAME_LEN) {
      setSaveAsError(`流程名称不能超过 ${MAX_WORKFLOW_NAME_LEN} 个字符`);
      return;
    }

    setSaveAsSubmitting(true);
    setSaveAsError('');
    try {
      const result = await saveAsWorkflowFromVersion({
        spaceId: globalState.spaceId,
        workflowId: globalState.workflowId,
        versionId: saveAsTarget.versionId,
        name: trimmedName,
      });

      setSaveAsTarget(null);

      try {
        await globalState.playgroundProps.refetchProjectResourceList?.();
      } catch {
        // Ignore sidebar refresh failure so success notification still shows
      }

      const newWorkflowId = result?.workflow_id;
      const createdName = result?.name || trimmedName;

      if (newWorkflowId) {
        Modal.success({
          title: '另存为新流程成功',
          content: `已基于版本 ${saveAsTarget.version} 创建新流程「${createdName}」。`,
          okText: '立即打开新流程',
          cancelText: '留在当前页面',
          hasCancel: true,
          onOk: () => {
            if (globalState.isInIDE) {
              globalState.getProjectApi()?.navigate(`/workflow/${newWorkflowId}`);
            } else {
              window.open(
                getWorkflowUrl({
                  space_id: globalState.spaceId,
                  workflow_id: newWorkflowId,
                }),
                '_blank',
              );
            }
          },
        });
      } else {
        Toast.success({
          content: `已另存为新流程「${createdName}」`,
          showClose: false,
        });
      }
    } catch (err) {
      setSaveAsError(extractErrorMessage(err, '另存为新流程失败'));
    } finally {
      setSaveAsSubmitting(false);
    }
  }, [globalState, saveAsName, saveAsTarget]);

  const saveAsModal = (
    <Modal
      visible={Boolean(saveAsTarget)}
      title="另存为新流程"
      okText="确认创建"
      cancelText="取消"
      width={440}
      confirmLoading={saveAsSubmitting}
      onOk={handleSaveAsConfirm}
      onCancel={closeSaveAsModal}
    >
      <div className="space-y-3">
        <Typography.Text type="secondary" size="small">
          将基于历史发布版本{' '}
          <span className="font-medium text-[#1D1C23]">
            {saveAsTarget?.version}
          </span>{' '}
          的画布内容在当前所属位置创建一个独立的新流程，不影响当前流程草稿。
        </Typography.Text>
        <div>
          <div className="mb-1.5 text-[13px] font-medium text-[#1D1C23]">
            新流程名称
          </div>
          <Input
            value={saveAsName}
            maxLength={MAX_WORKFLOW_NAME_LEN}
            placeholder="请输入新流程名称"
            onChange={val => {
              setSaveAsName(val);
              if (saveAsError) {
                setSaveAsError('');
              }
            }}
            onEnterPress={handleSaveAsConfirm}
          />
          {saveAsError ? (
            <div className="mt-1.5 text-[12px] text-[#E53E3E]">
              {saveAsError}
            </div>
          ) : null}
        </div>
      </div>
    </Modal>
  );

  return {
    previewLoadingId,
    exitingPreview,
    previewVersion,
    exitPreview,
    confirmRevertVersion,
    openSaveAsModal,
    saveAsModal,
  };
}
