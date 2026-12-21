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

import { axiosInstance } from '@coze-arch/bot-http';

export interface PublishedVersionItem {
  version_id: string;
  version: string;
  version_description: string;
  commit_id: string;
  creator_id: string;
  creator_name: string;
  creator_is_admin?: boolean;
  created_at: number;
}

export interface PublishedVersionDetail extends PublishedVersionItem {
  schema: string;
  input_params: string;
  output_params: string;
}

export interface RevertVersionResult {
  workflow_id: string;
  version_id: string;
  version: string;
}

export interface SaveAsFromVersionResult {
  workflow_id: string;
  name: string;
  app_id?: string;
}

interface ApiEnvelope<T> {
  code: number;
  msg: string;
  data: T;
}

// @coze-arch/bot-api installs a response interceptor on the shared axiosInstance
// that unwraps AxiosResponse to response.data ({ code, msg, data }).
function unwrapEnvelope<T>(res: unknown): T {
  const payload = res as ApiEnvelope<T> & { data?: ApiEnvelope<T> | T };
  if (
    payload &&
    typeof payload === 'object' &&
    'data' in payload &&
    payload.data &&
    typeof payload.data === 'object' &&
    'code' in payload.data &&
    'data' in payload.data
  ) {
    return (payload.data as ApiEnvelope<T>).data;
  }
  return (payload as ApiEnvelope<T>)?.data;
}

export async function getPublishedVersionList(
  spaceId: string,
  workflowId: string,
): Promise<PublishedVersionItem[]> {
  const res = await axiosInstance.get<
    ApiEnvelope<{ version_list: PublishedVersionItem[] }>
  >('/api/workflow_api/version_list', {
    params: {
      space_id: spaceId,
      workflow_id: workflowId,
    },
  });
  return unwrapEnvelope<{ version_list: PublishedVersionItem[] }>(res)?.version_list ?? [];
}

export async function getPublishedVersionDetail(
  spaceId: string,
  workflowId: string,
  versionId: string,
): Promise<PublishedVersionDetail> {
  const res = await axiosInstance.get<ApiEnvelope<PublishedVersionDetail>>(
    '/api/workflow_api/version_detail',
    {
      params: {
        space_id: spaceId,
        workflow_id: workflowId,
        version_id: versionId,
      },
    },
  );
  return unwrapEnvelope<PublishedVersionDetail>(res);
}

export async function revertToPublishedVersion(
  spaceId: string,
  workflowId: string,
  versionId: string,
): Promise<RevertVersionResult> {
  const res = await axiosInstance.post<ApiEnvelope<RevertVersionResult>>(
    '/api/workflow_api/revert_version',
    {
      space_id: spaceId,
      workflow_id: workflowId,
      version_id: versionId,
    },
  );
  return unwrapEnvelope<RevertVersionResult>(res);
}

export async function saveAsWorkflowFromVersion(params: {
  spaceId: string;
  workflowId: string;
  versionId: string;
  name: string;
  desc?: string;
}): Promise<SaveAsFromVersionResult> {
  const res = await axiosInstance.post<ApiEnvelope<SaveAsFromVersionResult>>(
    '/api/workflow_api/save_as_from_version',
    {
      space_id: params.spaceId,
      workflow_id: params.workflowId,
      version_id: params.versionId,
      name: params.name,
      desc: params.desc ?? '',
    },
  );
  return unwrapEnvelope<SaveAsFromVersionResult>(res);
}

export function extractErrorMessage(err: unknown, fallback: string): string {
  if (!err || typeof err !== 'object') {
    return fallback;
  }
  const e = err as {
    msg?: string;
    message?: string;
    response?: { data?: { msg?: string; message?: string } };
  };
  return (
    e.msg ||
    e.response?.data?.msg ||
    e.response?.data?.message ||
    e.message ||
    fallback
  );
}
