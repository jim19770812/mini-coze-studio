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
import React from 'react';

import { IconButton, Tooltip } from '@coze-arch/coze-design';
import { IconHistory } from '@coze-arch/bot-icons';

import { useGlobalState } from '../../../../hooks';

export {
  PublishedVersionDrawer,
  VersionPreviewBanner,
} from './components/published-version-drawer';

const WorkflowHistory = () => {
  const globalState = useGlobalState();
  const { versionHistoryDrawerVisible, isVersionPreview } = globalState;

  return (
    <Tooltip content="版本历史" position="bottom">
      <IconButton
        icon={<IconHistory />}
        color={
          versionHistoryDrawerVisible || isVersionPreview
            ? 'highlight'
            : 'secondary'
        }
        onClick={() => {
          globalState.updateConfig({
            versionHistoryDrawerVisible: !versionHistoryDrawerVisible,
          });
        }}
      />
    </Tooltip>
  );
};

export const HistoryButton = () => <WorkflowHistory />;
