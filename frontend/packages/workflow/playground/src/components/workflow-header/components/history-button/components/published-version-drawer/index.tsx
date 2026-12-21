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
import React, { useCallback, useEffect, useState } from 'react';

import dayjs from 'dayjs';
import {
  Button,
  IconButton,
  SideSheet,
  Spin,
  Tag,
  Toast,
  Tooltip,
  Typography,
} from '@coze-arch/coze-design';
import { IconCloseNoCycle, IconHistory } from '@coze-arch/bot-icons';
import {
  IconAlertTriangle,
  IconCopyStroked,
  IconEyeOpened,
  IconRefresh,
} from '@douyinfe/semi-icons';

import { getWorkflowOuterSideSheetHolder } from '../../../../../../utils/get-workflow-outer-side-sheet-holder';
import { useGlobalState } from '../../../../../../hooks';
import {
  extractErrorMessage,
  getPublishedVersionList,
  type PublishedVersionItem,
} from './api';
import { useVersionActions } from './use-version-actions';

const formatTimestamp = (ms?: number): string => {
  if (!ms) {
    return '-';
  }
  const d = dayjs(ms);
  return d.isValid() ? d.format('YYYY-MM-DD HH:mm:ss') : '-';
};

export const VersionPreviewBanner: React.FC = () => {
  const globalState = useGlobalState();
  const { isVersionPreview, previewVersionInfo } = globalState;
  const {
    exitingPreview,
    exitPreview,
    confirmRevertVersion,
    openSaveAsModal,
    saveAsModal,
  } = useVersionActions();

  if (!isVersionPreview || !previewVersionInfo) {
    return null;
  }

  return (
    <>
      <div
        className="flex items-center justify-between gap-3 px-4 py-2 border-b shrink-0"
        style={{
          backgroundColor: '#FFF7E6',
          borderColor: '#FFD591',
          zIndex: 20,
        }}
      >
        <div className="flex items-center gap-2 min-w-0">
          <IconAlertTriangle style={{ color: '#D46B08', flexShrink: 0 }} />
          <Tag color="yellow" size="mini" className="shrink-0">
            只读预览
          </Tag>
          <Typography.Text
            ellipsis={{ showTooltip: true }}
            className="text-[13px] text-[#873800]"
          >
            正在预览已发布版本{' '}
            <span className="font-semibold">{previewVersionInfo.version}</span>
            （发布于 {formatTimestamp(previewVersionInfo.createdAt)}
            {previewVersionInfo.creatorName
              ? ` · ${previewVersionInfo.creatorName}`
              : ''}
            ）— 当前画布已锁定，不会自动保存覆盖草稿
          </Typography.Text>
        </div>

        <div className="flex items-center gap-2 shrink-0">
          <Button
            size="small"
            color="primary"
            onClick={() => confirmRevertVersion(previewVersionInfo)}
          >
            恢复到此版本
          </Button>
          <Button
            size="small"
            color="secondary"
            onClick={() => openSaveAsModal(previewVersionInfo)}
          >
            另存为新流程
          </Button>
          <Button
            size="small"
            color="primary"
            loading={exitingPreview}
            style={{
              backgroundColor: '#FFFFFF',
              color: '#1D1C23',
              border: '1px solid #D9D9D9',
            }}
            onClick={exitPreview}
          >
            退出预览，回到当前草稿
          </Button>
        </div>
      </div>
      {saveAsModal}
    </>
  );
};

export const PublishedVersionDrawer: React.FC = () => {
  const globalState = useGlobalState();
  const visible = globalState.versionHistoryDrawerVisible;
  const { spaceId, workflowId, isVersionPreview, previewVersionInfo } =
    globalState;

  const [loading, setLoading] = useState(false);
  const [versions, setVersions] = useState<PublishedVersionItem[]>([]);
  const [loadError, setLoadError] = useState('');

  const {
    previewLoadingId,
    exitingPreview,
    previewVersion,
    exitPreview,
    confirmRevertVersion,
    openSaveAsModal,
    saveAsModal,
  } = useVersionActions();

  const fetchVersions = useCallback(async () => {
    if (!spaceId || !workflowId) {
      return;
    }
    setLoading(true);
    setLoadError('');
    try {
      const list = await getPublishedVersionList(spaceId, workflowId);
      setVersions(list);
    } catch (err) {
      const msg = extractErrorMessage(err, '获取已发布版本列表失败');
      setLoadError(msg);
      Toast.error({ content: msg, showClose: false });
    } finally {
      setLoading(false);
    }
  }, [spaceId, workflowId]);

  useEffect(() => {
    if (visible) {
      fetchVersions();
    }
  }, [visible, fetchVersions]);

  const handleClose = useCallback(() => {
    globalState.updateConfig({ versionHistoryDrawerVisible: false });
  }, [globalState]);

  return (
    <>
      {visible ? (
        <SideSheet
          width={420}
          visible={visible}
          motion={false}
          getPopupContainer={getWorkflowOuterSideSheetHolder}
          afterVisibleChange={() => requestAnimationFrame(() => undefined)}
          closable={false}
          mask={false}
          maskClosable={false}
        title={
          <div className="flex items-center justify-between w-full">
            <div className="flex items-center gap-2">
              <IconHistory />
              <Typography.Title heading={5} className="!m-0">
                版本历史
              </Typography.Title>
              {versions.length > 0 ? (
                <Tag size="mini" color="primary">
                  共 {versions.length} 个已发布版本
                </Tag>
              ) : null}
            </div>
            <div className="flex items-center gap-1">
              <Tooltip content="刷新版本列表">
                <IconButton
                  icon={<IconRefresh />}
                  color="secondary"
                  size="small"
                  loading={loading}
                  onClick={fetchVersions}
                />
              </Tooltip>
              <IconButton
                icon={<IconCloseNoCycle />}
                color="secondary"
                size="small"
                onClick={handleClose}
              />
            </div>
          </div>
        }
      >
        <div className="flex flex-col h-full">
          <div className="mb-3 px-3 py-2 rounded-lg bg-[#F7F8FA] text-[12px] leading-5 text-[#1D1C2399]">
            仅记录已发布的版本快照并全部保留。点击任意版本可只读预览画布，确认无误后可恢复到草稿或另存为新流程。
          </div>

          {isVersionPreview && previewVersionInfo ? (
            <div
              className="mb-3 px-3 py-2 rounded-lg flex items-center justify-between gap-2"
              style={{
                backgroundColor: '#FFF7E6',
                border: '1px solid #FFD591',
              }}
            >
              <span className="text-[12px] text-[#873800] truncate">
                当前正在预览：{previewVersionInfo.version}
              </span>
              <Button
                size="small"
                color="secondary"
                loading={exitingPreview}
                onClick={exitPreview}
              >
                回到当前草稿
              </Button>
            </div>
          ) : null}

          <div className="flex-1 overflow-y-auto pr-1">
            {loading && versions.length === 0 ? (
              <div className="flex items-center justify-center py-16">
                <Spin />
              </div>
            ) : loadError && versions.length === 0 ? (
              <div className="flex flex-col items-center justify-center py-14 text-center">
                <Typography.Text type="danger" className="mb-3">
                  {loadError}
                </Typography.Text>
                <Button size="small" color="secondary" onClick={fetchVersions}>
                  重试
                </Button>
              </div>
            ) : versions.length === 0 ? (
              <div className="flex flex-col items-center justify-center py-16 px-4 text-center">
                <div className="w-12 h-12 rounded-full bg-[#F2F3F5] flex items-center justify-center mb-3 text-[#86909C]">
                  <IconHistory />
                </div>
                <div className="text-[14px] font-medium text-[#1D1C23] mb-1">
                  暂无已发布版本
                </div>
                <div className="text-[12px] leading-5 text-[#1D1C2380]">
                  发布此流程（或发布所属应用）后，系统会自动在此永久保留每一次发布快照，方便随时预览与回滚。
                </div>
              </div>
            ) : (
              <div className="space-y-2.5 pb-4">
                {versions.map((item, idx) => {
                  const isPreviewingThis =
                    isVersionPreview &&
                    previewVersionInfo?.versionId === item.version_id;
                  const isLatest = idx === 0;
                  const isLoadingThis = previewLoadingId === item.version_id;
                  const target = {
                    versionId: item.version_id,
                    version: item.version,
                    versionDescription: item.version_description,
                    creatorName: item.creator_name,
                    createdAt: item.created_at,
                  };

                  return (
                    <div
                      key={item.version_id}
                      onClick={() => {
                        if (!isPreviewingThis && !isLoadingThis) {
                          previewVersion(target);
                        }
                      }}
                      className="rounded-lg p-3 transition-all cursor-pointer"
                      style={{
                        border: isPreviewingThis
                          ? '1px solid #4E40E5'
                          : '1px solid #E5E6EB',
                        backgroundColor: isPreviewingThis
                          ? '#F5F4FF'
                          : '#FFFFFF',
                      }}
                    >
                      <div className="flex items-center justify-between gap-2">
                        <div className="flex items-center gap-1.5 min-w-0">
                          <span className="font-semibold text-[14px] text-[#1D1C23] truncate">
                            {item.version}
                          </span>
                          {isLatest ? (
                            <Tag color="green" size="mini">
                              最新发布
                            </Tag>
                          ) : null}
                          {isPreviewingThis ? (
                            <Tag color="blue" size="mini">
                              预览中
                            </Tag>
                          ) : null}
                        </div>
                        <span className="text-[12px] text-[#1D1C2380] shrink-0">
                          {formatTimestamp(item.created_at)}
                        </span>
                      </div>

                      {item.creator_name ? (
                        <div className="mt-1 text-[12px] text-[#1D1C2380] flex items-center gap-1.5">
                          <span>发布人：{item.creator_name}</span>
                          {item.creator_is_admin ? (
                            <Tag color="orange" size="mini">
                              管理员
                            </Tag>
                          ) : null}
                        </div>
                      ) : null}

                      {item.version_description ? (
                        <div className="mt-1.5 text-[12px] leading-5 text-[#1D1C23B3] break-words">
                          {item.version_description}
                        </div>
                      ) : null}

                      <div
                        className="mt-2.5 pt-2 border-t border-[#F0F0F5] flex items-center gap-2"
                        onClick={e => e.stopPropagation()}
                      >
                        {isPreviewingThis ? (
                          <Button
                            size="small"
                            color="secondary"
                            loading={exitingPreview}
                            onClick={exitPreview}
                          >
                            退出预览
                          </Button>
                        ) : (
                          <Button
                            size="small"
                            color="secondary"
                            icon={<IconEyeOpened />}
                            loading={isLoadingThis}
                            onClick={() => previewVersion(target)}
                          >
                            预览
                          </Button>
                        )}
                        <Tooltip
                          content={
                            globalState.isLockedReadOnly
                              ? '当前流程被其他用户锁定（只读模式），无法恢复版本'
                              : undefined
                          }
                        >
                          <Button
                            size="small"
                            color="primary"
                            disabled={globalState.isLockedReadOnly}
                            onClick={() => confirmRevertVersion(target)}
                          >
                            恢复到此版本
                          </Button>
                        </Tooltip>
                        <Button
                          size="small"
                          color="secondary"
                          icon={<IconCopyStroked />}
                          onClick={() => openSaveAsModal(target)}
                        >
                          另存为新流程
                        </Button>
                      </div>
                    </div>
                  );
                })}
              </div>
            )}
          </div>
        </div>
      </SideSheet>
      ) : null}
      {saveAsModal}
    </>
  );
};
