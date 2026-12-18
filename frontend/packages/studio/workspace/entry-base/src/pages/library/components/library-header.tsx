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

import React, { useRef, useState } from 'react';

import { IconCozPlus, IconCozUpload } from '@coze-arch/coze-design/icons';
import { Button, Modal, Space, Toast } from '@coze-arch/coze-design';

import { type LibraryEntityConfig } from '../types';

export const LibraryHeader: React.FC<{
  entityConfigs: LibraryEntityConfig[];
  spaceId: string;
  reloadList?: () => void;
}> = ({ entityConfigs, spaceId, reloadList }) => {
  const onCreateClick = entityConfigs.find(
    config => config.onCreateClick,
  )?.onCreateClick;

  const fileInputRef = useRef<HTMLInputElement>(null);
  const [importing, setImporting] = useState(false);
  const [pendingFile, setPendingFile] = useState<File | null>(null);
  const [conflictInfo, setConflictInfo] = useState<{
    pluginId: string;
    pluginName: string;
  } | null>(null);

  const importPlugin = async (file: File, overwrite: boolean) => {
    setImporting(true);
    try {
      const formData = new FormData();
      formData.append('file', file);
      formData.append('space_id', spaceId);
      formData.append('overwrite', String(overwrite));

      const response = await fetch('/api/plugin_api/import_plugin', {
        method: 'POST',
        credentials: 'include',
        body: formData,
      });
      const result = await response.json();
      if (!response.ok || result?.code !== 0) {
        Toast.error(result?.msg || '导入插件失败');
        return;
      }

      if (result?.data?.conflict) {
        setPendingFile(file);
        setConflictInfo({
          pluginId: result.data.plugin_id || '',
          pluginName: result.data.plugin_name || '',
        });
        return;
      }

      setPendingFile(null);
      setConflictInfo(null);
      Toast.success('导入插件成功');
      reloadList?.();
    } catch (error) {
      Toast.error(error instanceof Error ? error.message : '导入插件失败');
    } finally {
      setImporting(false);
    }
  };

  const handleFileChange = async (e: React.ChangeEvent<HTMLInputElement>) => {
    const file = e.target.files?.[0];
    e.target.value = '';
    if (!file) {
      return;
    }
    await importPlugin(file, false);
  };

  return (
    <div className="flex items-center justify-between mb-[16px]">
      <div className="font-[500] text-[20px]">插件</div>
      <Space spacing={8}>
        <input
          ref={fileInputRef}
          type="file"
          accept=".zip,application/zip"
          className="hidden"
          onChange={handleFileChange}
        />
        <Button
          theme="light"
          type="secondary"
          icon={<IconCozUpload />}
          loading={importing}
          data-testid="workspace.library.header.import"
          onClick={() => {
            fileInputRef.current?.click();
          }}
        >
          导入
        </Button>
        <Button
          theme="solid"
          type="primary"
          icon={<IconCozPlus />}
          data-testid="workspace.library.header.create"
          onClick={() => {
            onCreateClick?.();
          }}
        >
          创建插件
        </Button>
      </Space>
      <Modal
        visible={Boolean(conflictInfo)}
        title="确认覆盖插件"
        okText="是，覆盖"
        cancelText="取消"
        okButtonColor="red"
        confirmLoading={importing}
        centered
        onOk={async () => {
          if (pendingFile) {
            await importPlugin(pendingFile, true);
          }
        }}
        onCancel={() => {
          setPendingFile(null);
          setConflictInfo(null);
        }}
      >
        {`插件「${conflictInfo?.pluginName || ''}」（ID: ${conflictInfo?.pluginId || ''}）已存在，是否删除原插件并导入新插件？`}
      </Modal>
    </div>
  );
};
