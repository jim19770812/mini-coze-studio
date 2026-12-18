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

import { useNavigate } from 'react-router-dom';
import { useState } from 'react';

import {
  ActionKey,
  PluginType,
  PublishStatus,
  ResType,
  type ResourceInfo,
} from '@coze-arch/idl/plugin_develop';
import { I18n } from '@coze-arch/i18n';
import { PluginDevelopApi } from '@coze-arch/bot-api';
import { useBotCodeEditOutPlugin } from '@coze-agent-ide/bot-plugin/hook';
import { CreateFormPluginModal } from '@coze-agent-ide/bot-plugin/component';
import { Tag, Toast, Table } from '@coze-arch/coze-design';

import { BaseLibraryItem } from '../../components/base-library-item';
import PluginDefaultIcon from '../../assets/plugin_default_icon.png';
import { type UseEntityConfigHook } from './types';

const { TableAction } = Table;

export const usePluginConfig: UseEntityConfigHook = ({
  spaceId,
  reloadList,
  getCommonActions,
}) => {
  const [showFormPluginModel, setShowFormPluginModel] = useState(false);
  const navigate = useNavigate();
  const { modal: editPluginCodeModal, open } = useBotCodeEditOutPlugin({
    modalProps: {
      onSuccess: reloadList,
    },
  });

  return {
    modals: (
      <>
        <CreateFormPluginModal
          isCreate={true}
          visible={showFormPluginModel}
          onSuccess={pluginID => {
            navigate(`/space/${spaceId}/plugin/${pluginID}`);
            reloadList();
          }}
          onCancel={() => {
            setShowFormPluginModel(false);
          }}
        />
        {editPluginCodeModal}
      </>
    ),
    config: {
      typeFilter: {
        label: I18n.t('library_resource_type_plugin'),
        value: ResType.Plugin,
      },
      onCreateClick: () => {
        setShowFormPluginModel(true);
      },
      target: [ResType.Plugin],
      onItemClick: (item: ResourceInfo) => {
        const editEnabled = Boolean(
          item.actions?.find(action => action.key === ActionKey.Edit)?.enable,
        );
        if (
          item.res_type === ResType.Plugin &&
          item.res_sub_type === 2 //Plugin：1-Http; 2-App; 6-Local；
        ) {
          const disable = !item.actions?.find(
            action => action.key === ActionKey.Delete,
          )?.enable;
          open(item.res_id || '', disable);
        } else if (!editEnabled) {
          Toast.info('仅创建者可编辑该全局插件，其他用户可在工作流中直接调用');
        } else {
          navigate(`/space/${spaceId}/plugin/${item.res_id}`);
        }
      },
      renderItem: item => (
        <BaseLibraryItem
          resourceInfo={item}
          defaultIcon={PluginDefaultIcon}
          tag={
            item.res_type === ResType.Plugin &&
            item.res_sub_type === PluginType.LOCAL ? (
              <Tag
                data-testid="workspace.library.item.tag"
                color="cyan"
                size="mini"
                className="flex-shrink-0 flex-grow-0"
              >
                {I18n.t('local_plugin_label')}
              </Tag>
            ) : null
          }
        />
      ),
      renderActions: (item: ResourceInfo) => {
        const deleteDisabled = !item.actions?.find(
          action => action.key === ActionKey.Delete,
        )?.enable;

        const deleteProps = {
          disabled: deleteDisabled,
          deleteDesc: I18n.t('library_delete_desc'),
          handler: async () => {
            await PluginDevelopApi.DelPlugin({ plugin_id: item.res_id });
            reloadList();
            Toast.success(I18n.t('Delete_success'));
          },
        };

        const isPublished = item.publish_status === PublishStatus.Published;
        const revertAction = {
          actionKey: 'revert_to_draft',
          actionText: '撤回到草稿',
          disabled: !isPublished || deleteDisabled,
          handler: async () => {
            try {
              const response = await fetch('/api/plugin_api/unpublish_plugin', {
                method: 'POST',
                credentials: 'include',
                headers: {
                  'Content-Type': 'application/json',
                },
                body: JSON.stringify({ plugin_id: item.res_id }),
              });
              const result = await response.json();
              if (!response.ok || result?.code !== 0) {
                Toast.error(result?.msg || '撤回到草稿失败');
                return;
              }
              reloadList();
              Toast.success('已撤回到草稿');
            } catch (error) {
              Toast.error(
                error instanceof Error ? error.message : '撤回到草稿失败',
              );
            }
          },
        };

        const exportAction = {
          actionKey: 'export_plugin',
          actionText: '导出',
          handler: async () => {
            try {
              const response = await fetch(
                `/api/plugin_api/export_plugin?plugin_id=${encodeURIComponent(item.res_id || '')}`,
                {
                  method: 'GET',
                  credentials: 'include',
                },
              );
              if (!response.ok) {
                Toast.error('导出插件失败');
                return;
              }
              const disposition =
                response.headers.get('Content-Disposition') || '';
              const utf8Match = disposition.match(/filename\*=UTF-8''([^;]+)/i);
              const fallbackMatch = disposition.match(/filename="?([^";]+)"?/i);
              const filename = utf8Match?.[1]
                ? decodeURIComponent(utf8Match[1])
                : fallbackMatch?.[1] ||
                  `${item.name || 'plugin'}_${item.res_id}.zip`;
              const blob = await response.blob();
              const url = URL.createObjectURL(blob);
              const a = document.createElement('a');
              a.href = url;
              a.download = filename;
              document.body.appendChild(a);
              a.click();
              a.remove();
              URL.revokeObjectURL(url);
              Toast.success('导出成功');
            } catch (error) {
              Toast.error(
                error instanceof Error ? error.message : '导出插件失败',
              );
            }
          },
        };

        return (
          <TableAction
            deleteProps={deleteProps}
            actionList={[
              exportAction,
              revertAction,
              ...(getCommonActions?.(item) ?? []),
            ]}
          />
        );
      },
    },
  };
};
