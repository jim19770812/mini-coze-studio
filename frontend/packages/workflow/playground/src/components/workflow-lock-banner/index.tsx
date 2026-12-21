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

import React, { useCallback, useEffect, useRef, useState } from 'react';

import { useService } from '@flowgram-adapter/free-layout-editor';
import { useAppCollabStore } from '@coze-workflow/base';
import { userStoreService } from '@coze-studio/user-store';
import { Button, Tag, Toast } from '@coze-arch/coze-design';

import { WorkflowSaveService } from '@/services';
import { useGlobalState } from '@/hooks';

export const WorkflowLockBanner: React.FC = () => {
  const globalState = useGlobalState();
  const saveService = useService<WorkflowSaveService>(WorkflowSaveService);
  const userInfo = userStoreService.useUserInfo();
  const currentUserId = userInfo?.user_id_str || '';
  const workflowLocks = useAppCollabStore(state => state.workflowLocks);

  const { projectId, workflowId, isLockedReadOnly, lockHolder, isVersionPreview } =
    globalState;

  const heldBySelfRef = useRef(false);
  const isLockedReadOnlyRef = useRef(false);
  isLockedReadOnlyRef.current = Boolean(isLockedReadOnly);
  const anchorRef = useRef<HTMLDivElement | null>(null);

  const [switchingToEdit, setSwitchingToEdit] = useState(false);

  const acquireLock = useCallback(async () => {
    if (!projectId || !workflowId) {
      return null;
    }
    try {
      const resp = await fetch('/api/app_api/workflow_lock/acquire', {
        method: 'POST',
        credentials: 'include',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({
          app_id: projectId,
          workflow_id: workflowId,
        }),
      });
      if (!resp.ok) {
        return null;
      }
      const result = await resp.json();
      if (result?.code !== 0 || !result?.data) {
        return null;
      }
      return result.data as {
        locked_by_self?: boolean;
        locked_by_other?: boolean;
        lock?: {
          user_id: string;
          user_name: string;
          email: string;
          is_admin: boolean;
        };
      };
    } catch {
      return null;
    }
  }, [projectId, workflowId]);

  const releaseLock = useCallback(
    (keepalive = false) => {
      if (!projectId || !workflowId || !heldBySelfRef.current) {
        return;
      }
      heldBySelfRef.current = false;
      useAppCollabStore.getState().setSelfLocked(workflowId, false);
      fetch('/api/app_api/workflow_lock/release', {
        method: 'POST',
        credentials: 'include',
        keepalive,
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({
          app_id: projectId,
          workflow_id: workflowId,
        }),
      }).catch(() => undefined);
    },
    [projectId, workflowId],
  );

  useEffect(() => {
    if (!projectId || !workflowId) {
      return;
    }
    let cancelled = false;

    const initLock = async () => {
      const res = await acquireLock();
      if (cancelled || !res) {
        return;
      }
      if (res.locked_by_other && res.lock) {
        heldBySelfRef.current = false;
        useAppCollabStore.getState().setSelfLocked(workflowId, false);
        globalState.updateConfig({
          isLockedReadOnly: true,
          lockHolder: {
            userId: res.lock.user_id,
            userName: res.lock.user_name,
            email: res.lock.email,
            isAdmin: res.lock.is_admin,
          },
        });
      } else if (res.locked_by_self) {
        heldBySelfRef.current = true;
        useAppCollabStore.getState().setSelfLocked(workflowId, true);
        globalState.updateConfig({
          isLockedReadOnly: false,
          lockHolder: null,
        });
      }
    };

    initLock();

    // Heartbeat every 1 second for all open workflow tabs held by self
    const timer = window.setInterval(() => {
      if (isLockedReadOnlyRef.current) {
        return;
      }
      const el = anchorRef.current;
      const detached = Boolean(el && !el.isConnected);
      if (detached) {
        if (heldBySelfRef.current) {
          releaseLock(true);
        }
        return;
      }
      if (!heldBySelfRef.current) {
        return;
      }
      acquireLock().then(res => {
        if (cancelled || !res) {
          return;
        }
        if (res.locked_by_self) {
          heldBySelfRef.current = true;
          useAppCollabStore.getState().setSelfLocked(workflowId, true);
        } else if (res.locked_by_other && res.lock) {
          heldBySelfRef.current = false;
          useAppCollabStore.getState().setSelfLocked(workflowId, false);
          globalState.updateConfig({
            isLockedReadOnly: true,
            lockHolder: {
              userId: res.lock.user_id,
              userName: res.lock.user_name,
              email: res.lock.email,
              isAdmin: res.lock.is_admin,
            },
          });
        }
      });
    }, 1000);

    const handleBeforeUnload = () => {
      releaseLock(true);
    };
    window.addEventListener('beforeunload', handleBeforeUnload);

    return () => {
      cancelled = true;
      window.clearInterval(timer);
      window.removeEventListener('beforeunload', handleBeforeUnload);
      releaseLock(true);
      globalState.updateConfig({
        isLockedReadOnly: false,
        lockHolder: null,
      });
    };
  }, [projectId, workflowId, acquireLock, releaseLock, globalState]);

  const handleSwitchToEdit = async () => {
    setSwitchingToEdit(true);
    try {
      const res = await acquireLock();
      if (res?.locked_by_other && res.lock) {
        globalState.updateConfig({
          isLockedReadOnly: true,
          lockHolder: {
            userId: res.lock.user_id,
            userName: res.lock.user_name,
            email: res.lock.email,
            isAdmin: res.lock.is_admin,
          },
        });
        Toast.warning('该流程已被其他用户重新锁定');
        return;
      }
      heldBySelfRef.current = true;
      useAppCollabStore.getState().setSelfLocked(workflowId, true);
      await saveService.reloadDocument({});
      globalState.updateConfig({
        isLockedReadOnly: false,
        lockHolder: null,
      });
      Toast.success('已切换为可编辑模式');
    } catch {
      Toast.error('切换编辑模式失败，请刷新页面重试');
    } finally {
      setSwitchingToEdit(false);
    }
  };

  if (!isLockedReadOnly || isVersionPreview) {
    return <div ref={anchorRef} style={{ display: 'none' }} />;
  }

  const polledLock = workflowId ? workflowLocks[workflowId] : undefined;
  const lockReleased =
    !polledLock || !polledLock.user_id || polledLock.user_id === currentUserId;

  const holderName =
    lockHolder?.userName || lockHolder?.email || lockHolder?.userId || '其他用户';

  return (
    <div
      ref={anchorRef}
      className="flex items-center justify-between px-[16px] py-[8px] text-[13px] shrink-0"
      style={{
        backgroundColor: '#FFF7E8',
        borderBottom: '1px solid #FFD591',
        color: '#873800',
      }}
      data-testid="workflow.lock.readonly-banner"
    >
      <div className="flex items-center gap-[8px] min-w-0">
        <Tag size="small" color="orange">
          只读模式
        </Tag>
        <span className="truncate">
          当前流程正在被 <strong>{holderName}</strong>
          {lockHolder?.isAdmin ? '（管理员）' : ''} 锁定，您可以拖拽、修改、试运行和另存为新流程，但无法保存。
        </span>
      </div>
      {lockReleased ? (
        <Button
          size="small"
          color="primary"
          loading={switchingToEdit}
          onClick={handleSwitchToEdit}
        >
          切换为编辑模式
        </Button>
      ) : null}
    </div>
  );
};
