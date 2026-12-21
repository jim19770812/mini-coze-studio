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

import React, { useCallback } from 'react';

import {
  useIDEService,
  ShortcutsService,
  CommandRegistry,
  Command,
} from '@coze-project-ide/framework';
import { useWorkflowResource } from '@coze-project-ide/biz-workflow';
import { BizResourceTypeEnum } from '@coze-project-ide/biz-components';
import { I18n } from '@coze-arch/i18n';
import { IconCozPlus } from '@coze-arch/coze-design/icons';
import { Image, Button } from '@coze-arch/coze-design';

import EnWorkflowFrame from '@/assets/en-workflow-frame.png';
import CnWorkflowFrame from '@/assets/cn-workflow-frame.png';

import { FullScreenButton } from '../toolbar/full-screen-button';
import { SidebarExpand } from '../sidebar-expand';
import { ShortcutItem } from './shortcut-item';

import styles from './styles.module.less';

// Coze shortcut needs to bind starling copy. If there is no bound copy, it will not be displayed for the time being.
// Avoid adding shortcuts to cause new wrong display
const SHOW_SHORTCUTS: string[] = [
  Command.Default.VIEW_CLOSE_ALL_WIDGET,
  Command.Default.VIEW_CLOSE_CURRENT_WIDGET,
  Command.Default.VIEW_CLOSE_OTHER_WIDGET,
];

export const WidgetDefaultRenderer = () => {
  const shortcutsService = useIDEService<ShortcutsService>(ShortcutsService);
  const commandRegistry = useIDEService<CommandRegistry>(CommandRegistry);
  const shortcutsList = shortcutsService.shortcutsHandlers
    .filter(shortcut => SHOW_SHORTCUTS.includes(shortcut.commandId))
    .map(shortcut => ({
      key: shortcut.commandId,
      label:
        commandRegistry.getCommand(shortcut.commandId)?.label ||
        shortcut.commandId,
      keybinding: shortcutsService.getShortcutByCommandId(shortcut.commandId),
    }));

  const { onCustomCreate, modals: workflowModals } = useWorkflowResource();

  const handleCreateWorkflow = useCallback(() => {
    onCustomCreate?.(BizResourceTypeEnum.Workflow);
  }, [onCustomCreate]);

  return (
    <div className={styles['default-container']}>
      {workflowModals}
      <div className={styles['icon-expand']}>
        <SidebarExpand />
      </div>
      <div className={styles['full-screen']}>
        <FullScreenButton />
      </div>
      <div className={styles.title}>{I18n.t('project_ide_welcome_title')}</div>
      <div className={styles['sub-title']}>
        {I18n.t('project_ide_welcome_describe')}
      </div>
      <div className={styles.gallery}>
        <div
          className={styles['gallery-block']}
          onClick={handleCreateWorkflow}
        >
          <Image
            preview={false}
            src={IS_OVERSEA ? EnWorkflowFrame : CnWorkflowFrame}
            width={320}
            height={160}
          />
          <div className={styles['gallery-title']}>创建新流程</div>
          <div className={styles['gallery-description']}>
            新建一个工作流并开始编排节点与逻辑
          </div>
          <Button
            className={styles['doc-search']}
            style={{ visibility: 'visible' }}
            icon={<IconCozPlus />}
            color="primary"
            onClick={e => {
              e.stopPropagation();
              handleCreateWorkflow();
            }}
          >
            创建新流程
          </Button>
        </div>
      </div>
      <div className={styles['shortcuts-list']}>
        {shortcutsList.map(item => (
          <ShortcutItem key={item.key} item={item} />
        ))}
      </div>
    </div>
  );
};
