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

import { create } from 'zustand';

export interface AppCollabMember {
  user_id: string;
  name: string;
  unique_name: string;
  email: string;
  avatar_url: string;
  role_type: number;
  is_admin: boolean;
  created_at: number;
}

export interface WorkflowLockInfo {
  workflow_id: string;
  user_id: string;
  user_name: string;
  email: string;
  is_admin: boolean;
  locked_at: number;
}

interface AppCollabState {
  appId: string;
  isAdmin: boolean;
  members: AppCollabMember[];
  workflowLocks: Record<string, WorkflowLockInfo>;
  selfLockedWorkflowIds: Record<string, boolean>;
  workflowLockTTLSeconds: number;
  collabPollIntervalSeconds: number;
  setPollData: (payload: {
    appId: string;
    isAdmin: boolean;
    members: AppCollabMember[];
    workflowLocks: Record<string, WorkflowLockInfo>;
    workflowLockTTLSeconds: number;
    collabPollIntervalSeconds: number;
  }) => void;
  setWorkflowLock: (workflowId: string, lock: WorkflowLockInfo | null) => void;
  setSelfLocked: (workflowId: string, locked: boolean) => void;
  setMembers: (isAdmin: boolean, members: AppCollabMember[]) => void;
  reset: () => void;
}

export const useAppCollabStore = create<AppCollabState>(set => ({
  appId: '',
  isAdmin: false,
  members: [],
  workflowLocks: {},
  selfLockedWorkflowIds: {},
  workflowLockTTLSeconds: 2,
  collabPollIntervalSeconds: 3,
  setPollData: payload =>
    set({
      appId: payload.appId,
      isAdmin: payload.isAdmin,
      members: payload.members,
      workflowLocks: payload.workflowLocks,
      workflowLockTTLSeconds: payload.workflowLockTTLSeconds || 2,
      collabPollIntervalSeconds: payload.collabPollIntervalSeconds || 3,
    }),
  setWorkflowLock: (workflowId, lock) =>
    set(state => {
      const next = { ...state.workflowLocks };
      if (lock) {
        next[workflowId] = lock;
      } else {
        delete next[workflowId];
      }
      return { workflowLocks: next };
    }),
  setSelfLocked: (workflowId, locked) =>
    set(state => {
      const next = { ...state.selfLockedWorkflowIds };
      if (locked) {
        next[workflowId] = true;
      } else {
        delete next[workflowId];
      }
      return { selfLockedWorkflowIds: next };
    }),
  setMembers: (isAdmin, members) => set({ isAdmin, members }),
  reset: () =>
    set({
      appId: '',
      isAdmin: false,
      members: [],
      workflowLocks: {},
      selfLockedWorkflowIds: {},
      workflowLockTTLSeconds: 2,
      collabPollIntervalSeconds: 3,
    }),
}));
