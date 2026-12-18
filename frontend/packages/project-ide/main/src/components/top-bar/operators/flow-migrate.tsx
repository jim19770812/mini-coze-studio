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

import { usePrimarySidebarStore } from '@coze-project-ide/biz-components';
import {
  Button,
  Checkbox,
  Modal,
  Space,
  Spin,
  Toast,
} from '@coze-arch/coze-design';

interface WorkflowListItem {
  workflow_id: string;
  name: string;
  desc?: string;
}

export const FlowMigrateButtons: React.FC<{
  spaceId: string;
  projectId: string;
}> = ({ spaceId, projectId }) => {
  const refetchResource = usePrimarySidebarStore(state => state.refetch);
  const fileInputRef = useRef<HTMLInputElement | null>(null);

  const [exportModalOpen, setExportModalOpen] = useState(false);
  const [loadingFlows, setLoadingFlows] = useState(false);
  const [exporting, setExporting] = useState(false);
  const [importing, setImporting] = useState(false);
  const [flows, setFlows] = useState<WorkflowListItem[]>([]);
  const [selectedIds, setSelectedIds] = useState<string[]>([]);

  const openExportModal = async () => {
    setExportModalOpen(true);
    setLoadingFlows(true);
    try {
      const allFlows: WorkflowListItem[] = [];
      let page = 1;
      const pageSize = 99;
      while (true) {
        const response = await fetch('/api/workflow_api/workflow_list', {
          method: 'POST',
          credentials: 'include',
          headers: { 'Content-Type': 'application/json' },
          body: JSON.stringify({
            page,
            size: pageSize,
            space_id: spaceId,
            project_id: projectId,
          }),
        });
        const result = await response.json();
        if (!response.ok || (result?.code !== undefined && result.code !== 0)) {
          throw new Error(result?.msg || '获取流程列表失败');
        }
        const list: WorkflowListItem[] =
          result?.data?.workflow_list ?? result?.workflow_list ?? [];
        allFlows.push(...list);
        if (list.length < pageSize) {
          break;
        }
        page += 1;
      }
      setFlows(allFlows);
      setSelectedIds(allFlows.map(item => item.workflow_id));
    } catch (error) {
      Toast.error(
        error instanceof Error ? error.message : '获取流程列表失败',
      );
      setFlows([]);
      setSelectedIds([]);
    } finally {
      setLoadingFlows(false);
    }
  };

  const saveZipBlob = async (blob: Blob, defaultName: string) => {
    const normalizedName = defaultName.endsWith('.zip')
      ? defaultName
      : `${defaultName}.zip`;

    const win = window as Window & {
      showSaveFilePicker?: (options?: {
        suggestedName?: string;
        types?: Array<{
          description?: string;
          accept: Record<string, string[]>;
        }>;
      }) => Promise<{
        createWritable: () => Promise<{
          write: (data: Blob) => Promise<void>;
          close: () => Promise<void>;
        }>;
      }>;
    };

    if (typeof win.showSaveFilePicker === 'function') {
      try {
        const handle = await win.showSaveFilePicker({
          suggestedName: normalizedName,
          types: [
            {
              description: 'Coze Flows ZIP',
              accept: { 'application/zip': ['.zip'] },
            },
          ],
        });
        const writable = await handle.createWritable();
        await writable.write(blob);
        await writable.close();
        return;
      } catch (err) {
        if (err instanceof DOMException && err.name === 'AbortError') {
          throw err;
        }
      }
    }

    const url = URL.createObjectURL(blob);
    const a = document.createElement('a');
    a.href = url;
    a.download = normalizedName;
    document.body.appendChild(a);
    a.click();
    document.body.removeChild(a);
    URL.revokeObjectURL(url);
  };

  const handleConfirmExport = async () => {
    if (selectedIds.length === 0) {
      Toast.warning('请至少选择一个要导出的流程');
      return;
    }
    setExporting(true);
    try {
      const response = await fetch('/api/workflow_api/export_app_flows', {
        method: 'POST',
        credentials: 'include',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({
          app_id: projectId,
          space_id: spaceId,
          workflow_ids: selectedIds,
        }),
      });
      if (!response.ok) {
        const text = await response.text();
        let msg = '导出流程失败';
        try {
          msg = JSON.parse(text)?.msg || msg;
        } catch {
          // ignore
        }
        Toast.error(msg);
        return;
      }
      const contentType = response.headers.get('content-type') || '';
      if (contentType.includes('application/json')) {
        const errJson = await response.json();
        Toast.error(errJson?.msg || '导出流程失败');
        return;
      }
      const blob = await response.blob();
      await saveZipBlob(blob, `coze_flows_${projectId}.zip`);
      setExportModalOpen(false);
      Toast.success('流程导出成功');
    } catch (error) {
      if (error instanceof DOMException && error.name === 'AbortError') {
        return;
      }
      Toast.error(error instanceof Error ? error.message : '导出流程失败');
    } finally {
      setExporting(false);
    }
  };

  const submitImportFile = async (file: File, overwrite: boolean) => {
    const formData = new FormData();
    formData.append('app_id', projectId);
    formData.append('space_id', spaceId);
    formData.append('overwrite', overwrite ? 'true' : 'false');
    formData.append('file', file);

    const response = await fetch('/api/workflow_api/import_app_flows', {
      method: 'POST',
      credentials: 'include',
      body: formData,
    });
    const result = await response.json();
    if (!response.ok || result?.code !== 0) {
      throw new Error(result?.msg || '导入流程失败');
    }
    return result?.data as {
      need_confirm?: boolean;
      conflict_names?: string[];
      imported_count?: number;
    };
  };

  const processSelectedFile = async (file: File) => {
    setImporting(true);
    try {
      const data = await submitImportFile(file, false);
      if (data?.need_confirm) {
        Modal.confirm({
          title: '存在同名流程，是否覆盖？',
          content: `目标应用中已存在以下同名流程：${(data.conflict_names || []).join('、')}。确认覆盖将替换原有流程。`,
          okText: '确认覆盖',
          cancelText: '取消',
          onOk: async () => {
            await submitImportFile(file, true);
            refetchResource();
            Toast.success('流程已覆盖导入');
          },
        });
        return;
      }
      refetchResource();
      Toast.success(`成功导入 ${data?.imported_count ?? 0} 个流程`);
    } catch (error) {
      Toast.error(error instanceof Error ? error.message : '导入流程失败');
    } finally {
      setImporting(false);
    }
  };

  const handleOpenImportPicker = async () => {
    const win = window as Window & {
      showOpenFilePicker?: (options?: {
        multiple?: boolean;
        excludeAcceptAllOption?: boolean;
        types?: Array<{
          description?: string;
          accept: Record<string, string[]>;
        }>;
      }) => Promise<Array<{ getFile: () => Promise<File> }>>;
    };

    if (typeof win.showOpenFilePicker === 'function') {
      try {
        const [handle] = await win.showOpenFilePicker({
          multiple: false,
          excludeAcceptAllOption: true,
          types: [
            {
              description: 'ZIP 压缩包 (*.zip)',
              accept: { 'application/zip': ['.zip'] },
            },
          ],
        });
        if (handle) {
          const file = await handle.getFile();
          await processSelectedFile(file);
        }
        return;
      } catch (err) {
        if (err instanceof DOMException && err.name === 'AbortError') {
          return;
        }
      }
    }

    fileInputRef.current?.click();
  };

  const handleFileChange = async (e: React.ChangeEvent<HTMLInputElement>) => {
    const file = e.target.files?.[0];
    e.target.value = '';
    if (!file) {
      return;
    }
    await processSelectedFile(file);
  };

  const allSelected =
    flows.length > 0 && selectedIds.length === flows.length;

  return (
    <>
      <input
        ref={fileInputRef}
        type="file"
        accept=".zip"
        style={{ display: 'none' }}
        onChange={handleFileChange}
      />
      <Button
        color="primary"
        onClick={openExportModal}
        data-testid="project.ide.export-flows-button"
      >
        导出流程
      </Button>
      <Button
        color="primary"
        loading={importing}
        onClick={handleOpenImportPicker}
        data-testid="project.ide.import-flows-button"
      >
        导入流程
      </Button>
      <Modal
        title="导出流程"
        visible={exportModalOpen}
        onCancel={() => setExportModalOpen(false)}
        onOk={handleConfirmExport}
        confirmLoading={exporting}
        okText="导出"
        cancelText="取消"
        width={480}
      >
        {loadingFlows ? (
          <div className="flex justify-center py-[24px]">
            <Spin />
          </div>
        ) : flows.length === 0 ? (
          <div className="py-[16px] text-center coz-fg-secondary">
            当前应用暂无可导出的流程
          </div>
        ) : (
          <div className="flex flex-col gap-[12px]">
            <div className="flex items-center justify-between border-b pb-[8px]">
              <Checkbox
                checked={allSelected}
                indeterminate={
                  selectedIds.length > 0 && selectedIds.length < flows.length
                }
                onChange={e => {
                  setSelectedIds(
                    e.target.checked ? flows.map(f => f.workflow_id) : [],
                  );
                }}
              >
                全选（已选 {selectedIds.length}/{flows.length}）
              </Checkbox>
              <Button
                size="small"
                color="secondary"
                onClick={() => setSelectedIds([])}
              >
                取消选中
              </Button>
            </div>
            <div className="max-h-[260px] overflow-y-auto">
              <Checkbox.Group
                value={selectedIds}
                onChange={vals => setSelectedIds(vals as string[])}
              >
                <Space vertical align="start" spacing={8} className="w-full">
                  {flows.map(flow => (
                    <Checkbox key={flow.workflow_id} value={flow.workflow_id}>
                      {flow.name}
                    </Checkbox>
                  ))}
                </Space>
              </Checkbox.Group>
            </div>
          </div>
        )}
      </Modal>
    </>
  );
};
