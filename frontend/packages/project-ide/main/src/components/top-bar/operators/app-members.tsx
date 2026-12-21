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

import React, { useCallback, useEffect, useMemo, useRef, useState } from 'react';

import {
  type AppCollabMember,
  type WorkflowLockInfo,
  useAppCollabStore,
} from '@coze-workflow/base';
import { usePrimarySidebarStore } from '@coze-project-ide/biz-components';
import {
  Avatar,
  Button,
  Checkbox,
  Input,
  Modal,
  Popconfirm,
  Spin,
  Tag,
  Toast,
} from '@coze-arch/coze-design';

interface CandidateUser {
  user_id: string;
  name: string;
  unique_name: string;
  email: string;
  avatar_url: string;
  already_member: boolean;
}

export const AppMembersButton: React.FC<{ projectId: string }> = ({
  projectId,
}) => {
  const members = useAppCollabStore(state => state.members);
  const isAdmin = useAppCollabStore(state => state.isAdmin);
  const pollIntervalSec = useAppCollabStore(
    state => state.collabPollIntervalSeconds,
  );
  const setPollData = useAppCollabStore(state => state.setPollData);
  const resetCollab = useAppCollabStore(state => state.reset);
  const fetchResourceSidebar = usePrimarySidebarStore(
    state => state.fetchResource,
  );
  const sidebarSpaceId = usePrimarySidebarStore(state => state.spaceId);
  const sidebarVersion = usePrimarySidebarStore(state => state.version);
  const lastWorkflowSigRef = useRef<string | null>(null);

  const [membersModalOpen, setMembersModalOpen] = useState(false);
  const [addModalOpen, setAddModalOpen] = useState(false);
  const [keyword, setKeyword] = useState('');
  const [candidates, setCandidates] = useState<CandidateUser[]>([]);
  const [loadingCandidates, setLoadingCandidates] = useState(false);
  const [selectedUserIds, setSelectedUserIds] = useState<string[]>([]);
  const [submittingAdd, setSubmittingAdd] = useState(false);
  const [removingUserId, setRemovingUserId] = useState<string | null>(null);

  const fetchPoll = useCallback(async () => {
    if (!projectId) {
      return;
    }
    try {
      const resp = await fetch(
        `/api/app_api/collab/poll?app_id=${encodeURIComponent(projectId)}`,
        {
          method: 'GET',
          credentials: 'include',
        },
      );
      if (!resp.ok) {
        return;
      }
      const result = await resp.json();
      if (result?.code !== 0 || !result?.data) {
        return;
      }
      const d = result.data as {
        app_id?: string;
        is_admin?: boolean;
        members?: AppCollabMember[];
        workflow_locks?: Record<string, WorkflowLockInfo>;
        workflow_signature?: string;
        workflow_lock_ttl_seconds?: number;
        collab_poll_interval_seconds?: number;
      };
      setPollData({
        appId: d.app_id || projectId,
        isAdmin: Boolean(d.is_admin),
        members: Array.isArray(d.members) ? d.members : [],
        workflowLocks: d.workflow_locks || {},
        workflowLockTTLSeconds: Number(d.workflow_lock_ttl_seconds) || 2,
        collabPollIntervalSeconds: Number(d.collab_poll_interval_seconds) || 3,
      });
      if (typeof d.workflow_signature === 'string') {
        if (
          lastWorkflowSigRef.current !== null &&
          d.workflow_signature !== lastWorkflowSigRef.current
        ) {
          if (sidebarSpaceId) {
            fetchResourceSidebar?.(sidebarSpaceId, projectId, sidebarVersion);
          }
        }
        lastWorkflowSigRef.current = d.workflow_signature;
      }

      // Report currently self-locked workflows to Redis on every poll cycle
      const selfLockedIds = Object.keys(
        useAppCollabStore.getState().selfLockedWorkflowIds || {},
      );
      if (selfLockedIds.length > 0) {
        selfLockedIds.forEach(wfId => {
          fetch('/api/app_api/workflow_lock/acquire', {
            method: 'POST',
            credentials: 'include',
            headers: { 'Content-Type': 'application/json' },
            body: JSON.stringify({
              app_id: projectId,
              workflow_id: wfId,
            }),
          }).catch(() => undefined);
        });
      }
    } catch {
      // Ignore transient polling failures
    }
  }, [projectId, setPollData, fetchResourceSidebar, sidebarSpaceId, sidebarVersion]);

  useEffect(() => {
    if (!projectId) {
      return;
    }
    fetchPoll();
    const intervalMs = Math.max(1, pollIntervalSec || 3) * 1000;
    const timer = window.setInterval(fetchPoll, intervalMs);
    return () => {
      window.clearInterval(timer);
    };
  }, [projectId, pollIntervalSec, fetchPoll]);

  useEffect(() => () => resetCollab(), [projectId, resetCollab]);

  const fetchCandidates = useCallback(
    async (kw: string) => {
      if (!projectId) {
        return;
      }
      setLoadingCandidates(true);
      try {
        const resp = await fetch(
          `/api/app_api/candidate_users?app_id=${encodeURIComponent(
            projectId,
          )}&keyword=${encodeURIComponent(kw)}`,
          {
            method: 'GET',
            credentials: 'include',
          },
        );
        const result = await resp.json();
        if (!resp.ok || result?.code !== 0) {
          throw new Error(result?.msg || '获取用户清单失败');
        }
        setCandidates(result?.data?.users ?? []);
      } catch (err) {
        Toast.error(
          err instanceof Error ? err.message : '获取用户清单失败',
        );
      } finally {
        setLoadingCandidates(false);
      }
    },
    [projectId],
  );

  const openAddModal = () => {
    setKeyword('');
    setSelectedUserIds([]);
    setAddModalOpen(true);
    fetchCandidates('');
  };

  const filteredCandidates = useMemo(() => {
    const q = keyword.trim().toLowerCase();
    if (!q) {
      return candidates;
    }
    return candidates.filter(
      u =>
        u.name?.toLowerCase().includes(q) ||
        u.email?.toLowerCase().includes(q) ||
        u.unique_name?.toLowerCase().includes(q),
    );
  }, [candidates, keyword]);

  const handleConfirmAdd = async () => {
    if (selectedUserIds.length === 0) {
      Toast.warning('请至少选择一个用户');
      return;
    }
    setSubmittingAdd(true);
    try {
      const resp = await fetch('/api/app_api/members/add', {
        method: 'POST',
        credentials: 'include',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({
          app_id: projectId,
          user_ids: selectedUserIds,
        }),
      });
      const result = await resp.json();
      if (!resp.ok || result?.code !== 0) {
        throw new Error(result?.msg || '添加用户失败');
      }
      Toast.success('添加成功');
      setAddModalOpen(false);
      await fetchPoll();
    } catch (err) {
      Toast.error(err instanceof Error ? err.message : '添加用户失败');
    } finally {
      setSubmittingAdd(false);
    }
  };

  const handleRemoveMember = async (userId: string) => {
    setRemovingUserId(userId);
    try {
      const resp = await fetch('/api/app_api/members/remove', {
        method: 'POST',
        credentials: 'include',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({
          app_id: projectId,
          user_id: userId,
        }),
      });
      const result = await resp.json();
      if (!resp.ok || result?.code !== 0) {
        throw new Error(result?.msg || '移除用户失败');
      }
      Toast.success('已移除该成员');
      await fetchPoll();
    } catch (err) {
      Toast.error(err instanceof Error ? err.message : '移除用户失败');
    } finally {
      setRemovingUserId(null);
    }
  };

  return (
    <>
      <div className="flex items-center gap-[4px]">
        <Button
          color="secondary"
          onClick={() => {
            fetchPoll();
            setMembersModalOpen(true);
          }}
          data-testid="project.ide.app-members-button"
        >
          协作用户管理
        </Button>
        <span className="text-[12px] text-[#1D1C2380] whitespace-nowrap">
          {members.length}人
        </span>
      </div>

      <Modal
        title="协作用户管理"
        visible={membersModalOpen}
        onCancel={() => setMembersModalOpen(false)}
        footer={
          <div className="flex items-center justify-between w-full">
            <span className="text-[12px] text-[#1D1C2380]">
              {isAdmin
                ? '管理员可添加或移除协作用户（管理员不可被删除）'
                : '仅管理员可添加或移除协作用户'}
            </span>
            <div className="flex items-center gap-[8px]">
              {isAdmin ? (
                <Button color="primary" onClick={openAddModal}>
                  添加用户
                </Button>
              ) : null}
              <Button
                color="secondary"
                onClick={() => setMembersModalOpen(false)}
              >
                关闭
              </Button>
            </div>
          </div>
        }
        width={540}
      >
        <div className="max-h-[360px] overflow-y-auto flex flex-col gap-[8px]">
          {members.map(m => (
            <div
              key={m.user_id}
              className="flex items-center justify-between px-[12px] py-[8px] rounded-[8px] border border-[#E5E6EB]"
            >
              <div className="flex items-center gap-[10px] min-w-0">
                <Avatar size="small" src={m.avatar_url}>
                  {(m.name || m.email || 'U').slice(0, 1).toUpperCase()}
                </Avatar>
                <div className="min-w-0">
                  <div className="flex items-center gap-[6px]">
                    <span className="text-[13px] font-medium text-[#1D1C23] truncate">
                      {m.name || m.email}
                    </span>
                    {m.is_admin ? (
                      <Tag size="mini" color="orange">
                        管理员
                      </Tag>
                    ) : (
                      <Tag size="mini" color="grey">
                        成员
                      </Tag>
                    )}
                  </div>
                  <div className="text-[12px] text-[#1D1C2380] truncate">
                    {m.email}
                  </div>
                </div>
              </div>
              {isAdmin && !m.is_admin ? (
                <Popconfirm
                  title="确认移除该用户？"
                  content="移除后该用户将无法查看和编辑此应用中的流程。"
                  onConfirm={() => handleRemoveMember(m.user_id)}
                >
                  <Button
                    size="small"
                    color="danger"
                    loading={removingUserId === m.user_id}
                  >
                    移除
                  </Button>
                </Popconfirm>
              ) : null}
            </div>
          ))}
          {members.length === 0 ? (
            <div className="py-[24px] text-center text-[#1D1C2380]">
              暂无成员数据
            </div>
          ) : null}
        </div>
      </Modal>

      <Modal
        title="添加协作用户"
        visible={addModalOpen}
        onCancel={() => setAddModalOpen(false)}
        onOk={handleConfirmAdd}
        confirmLoading={submittingAdd}
        okText={`确认添加${selectedUserIds.length > 0 ? ` (${selectedUserIds.length})` : ''}`}
        cancelText="取消"
        width={520}
      >
        <div className="flex flex-col gap-[12px]">
          <Input
            placeholder="按用户名或邮箱快速查找..."
            value={keyword}
            onChange={val => setKeyword(val)}
            showClear
          />
          <div className="max-h-[300px] overflow-y-auto flex flex-col gap-[6px]">
            {loadingCandidates ? (
              <div className="flex justify-center py-[24px]">
                <Spin />
              </div>
            ) : filteredCandidates.length === 0 ? (
              <div className="py-[24px] text-center text-[#1D1C2380]">
                未找到匹配的用户
              </div>
            ) : (
              filteredCandidates.map(u => {
                const checked =
                  u.already_member || selectedUserIds.includes(u.user_id);
                return (
                  <div
                    key={u.user_id}
                    className="flex items-center justify-between px-[10px] py-[8px] rounded-[6px] border border-[#F0F0F5]"
                  >
                    <Checkbox
                      checked={checked}
                      disabled={u.already_member}
                      onChange={e => {
                        if (u.already_member) {
                          return;
                        }
                        setSelectedUserIds(prev =>
                          e.target.checked
                            ? [...prev, u.user_id]
                            : prev.filter(id => id !== u.user_id),
                        );
                      }}
                    >
                      <div className="flex items-center gap-[8px]">
                        <Avatar size="extra-small" src={u.avatar_url}>
                          {(u.name || u.email || 'U').slice(0, 1).toUpperCase()}
                        </Avatar>
                        <div>
                          <div className="text-[13px] text-[#1D1C23]">
                            {u.name || u.email}
                            {u.already_member ? (
                              <Tag size="mini" color="grey" className="ml-[6px]">
                                已加入
                              </Tag>
                            ) : null}
                          </div>
                          <div className="text-[12px] text-[#1D1C2380]">
                            {u.email}
                          </div>
                        </div>
                      </div>
                    </Checkbox>
                  </div>
                );
              })
            )}
          </div>
        </div>
      </Modal>
    </>
  );
};
