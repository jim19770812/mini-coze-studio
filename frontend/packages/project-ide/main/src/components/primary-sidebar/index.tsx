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

import React, {
  useState,
  useEffect,
  useCallback,
  useRef,
  lazy,
  Suspense,
} from 'react';

import classnames from 'classnames';
import { withQueryClient } from '@coze-workflow/base';
import {
  ApplicationShell,
  useIDEService,
  useProjectIDEServices,
} from '@coze-project-ide/framework';
import { useResourceList } from '@coze-project-ide/biz-components';
import { I18n } from '@coze-arch/i18n';
import {
  IconCozSideExpand,
  IconCozBinding,
} from '@coze-arch/coze-design/icons';
import { IconButton, Button } from '@coze-arch/coze-design';
import { useFlags } from '@coze-arch/bot-flags';

import { ResourceList } from '../resource-list';
import { HEADER_HEIGHT } from '../../constants/styles';

import styles from './styles.module.less';

const ResourceTreeModal = lazy(() =>
  import('../resource-tree-modal').then(exps => ({
    default: exps.ResourceTreeModal,
  })),
);

const SIDEBAR_WIDTH_STORAGE_KEY = 'projectIDE.primarySidebarWidth';
const DEFAULT_SIDEBAR_WIDTH = 268;
const MIN_SIDEBAR_WIDTH = 160;
const MIN_CANVAS_WIDTH = 380;
const BOX_SPACING = 6;

const getMaxSidebarWidth = (shell?: ApplicationShell) => {
  const boxParent = shell?.primarySidebar?.parent;
  const containerWidth = boxParent?.node?.clientWidth || window.innerWidth;
  let siblingMinWidth = MIN_CANVAS_WIDTH;
  const layoutWithWidgets = boxParent?.layout as {
    widgets?: ReadonlyArray<{ node?: HTMLElement }>;
  } | null;
  const mainWidget = layoutWithWidgets?.widgets?.find(
    w => w !== shell?.primarySidebar,
  );
  if (mainWidget?.node) {
    const computedMin = parseFloat(
      window.getComputedStyle(mainWidget.node).minWidth,
    );
    if (Number.isFinite(computedMin) && computedMin > siblingMinWidth) {
      siblingMinWidth = computedMin;
    }
  }
  return Math.max(
    MIN_SIDEBAR_WIDTH,
    Math.floor(containerWidth - siblingMinWidth - BOX_SPACING),
  );
};

const clampSidebarWidth = (w: number, shell?: ApplicationShell) => {
  const maxWidth = getMaxSidebarWidth(shell);
  return Math.max(MIN_SIDEBAR_WIDTH, Math.min(maxWidth, Math.round(w)));
};

const applySidebarWidth = (w: number, shell?: ApplicationShell) => {
  const clamped = clampSidebarWidth(w, shell);
  document.documentElement.style.setProperty(
    '--project-ide-primary-sidebar-width',
    `${clamped}px`,
  );
  // customLayout puts primarySidebar & middleContentPanel inside mainDockPanel (BoxPanel),
  // so calling fit() on primarySidebar.parent recalculates BoxLayout and resizes both panes.
  const boxParent = shell?.primarySidebar?.parent;
  if (boxParent) {
    boxParent.fit();
  } else {
    shell?.leftRightSplitLayout?.parent?.fit();
    shell?.update();
  }
  return clamped;
};

const PrimarySidebarCore = ({
  hideExpand,
  idPrefix,
}: {
  hideExpand?: boolean;
  idPrefix?: string;
}) => {
  const projectIDEServices = useProjectIDEServices();
  const shell = useIDEService<ApplicationShell>(ApplicationShell);
  const { workflowResource } = useResourceList();
  const [modalVisible, setModalVisible] = useState(false);
  const [isDragging, setIsDragging] = useState(false);
  const isInternalResizeRef = useRef(false);
  const currentWidthRef = useRef(DEFAULT_SIDEBAR_WIDTH);
  const rafDispatchRef = useRef<number | null>(null);
  const [FLAGS] = useFlags();

  const notifyWindowResize = useCallback(() => {
    if (rafDispatchRef.current !== null) {
      cancelAnimationFrame(rafDispatchRef.current);
    }
    rafDispatchRef.current = requestAnimationFrame(() => {
      rafDispatchRef.current = null;
      isInternalResizeRef.current = true;
      window.dispatchEvent(new Event('resize'));
      isInternalResizeRef.current = false;
    });
  }, []);

  useEffect(() => {
    const saved = Number(localStorage.getItem(SIDEBAR_WIDTH_STORAGE_KEY));
    const initialWidth =
      Number.isFinite(saved) && saved > 0 ? saved : DEFAULT_SIDEBAR_WIDTH;
    currentWidthRef.current = applySidebarWidth(initialWidth, shell);
    const rafId = requestAnimationFrame(() => {
      currentWidthRef.current = applySidebarWidth(
        currentWidthRef.current,
        shell,
      );
      notifyWindowResize();
    });

    const handleWindowResize = () => {
      if (isInternalResizeRef.current) {
        return;
      }
      const next = clampSidebarWidth(currentWidthRef.current, shell);
      if (next !== currentWidthRef.current) {
        currentWidthRef.current = applySidebarWidth(next, shell);
      }
    };
    window.addEventListener('resize', handleWindowResize);

    return () => {
      cancelAnimationFrame(rafId);
      if (rafDispatchRef.current !== null) {
        cancelAnimationFrame(rafDispatchRef.current);
        rafDispatchRef.current = null;
      }
      window.removeEventListener('resize', handleWindowResize);
    };
  }, [shell, notifyWindowResize]);

  const handleResizeStart = useCallback(
    (e: React.MouseEvent) => {
      e.preventDefault();
      e.stopPropagation();
      const sidebarEl =
        shell?.primarySidebar?.node ||
        document.getElementById('flowide-primary-sidebar');
      const startWidth =
        sidebarEl?.getBoundingClientRect().width ||
        currentWidthRef.current ||
        DEFAULT_SIDEBAR_WIDTH;
      const startX = e.clientX;
      let latestWidth = startWidth;
      setIsDragging(true);
      document.body.style.cursor = 'col-resize';
      document.body.style.userSelect = 'none';

      const handleMouseMove = (moveEvent: MouseEvent) => {
        const delta = moveEvent.clientX - startX;
        latestWidth = applySidebarWidth(startWidth + delta, shell);
        currentWidthRef.current = latestWidth;
        notifyWindowResize();
      };

      const handleMouseUp = () => {
        window.removeEventListener('mousemove', handleMouseMove);
        window.removeEventListener('mouseup', handleMouseUp);
        setIsDragging(false);
        document.body.style.cursor = '';
        document.body.style.userSelect = '';
        localStorage.setItem(
          SIDEBAR_WIDTH_STORAGE_KEY,
          String(Math.round(latestWidth)),
        );
        currentWidthRef.current = applySidebarWidth(latestWidth, shell);
        notifyWindowResize();
      };

      window.addEventListener('mousemove', handleMouseMove);
      window.addEventListener('mouseup', handleMouseUp);
    },
    [shell, notifyWindowResize],
  );

  const handleResizeReset = useCallback(() => {
    currentWidthRef.current = applySidebarWidth(DEFAULT_SIDEBAR_WIDTH, shell);
    localStorage.setItem(
      SIDEBAR_WIDTH_STORAGE_KEY,
      String(currentWidthRef.current),
    );
    notifyWindowResize();
  }, [shell, notifyWindowResize]);

  const handleExpand = () => {
    projectIDEServices.view.primarySidebar.changeVisible(false);
  };

  return (
    <div className={styles['primary-sidebar']}>
      <div
        className={classnames(
          styles['primary-sidebar-header'],
          `h-[${HEADER_HEIGHT}px]`,
        )}
      >
        <div className={styles.title}>
          {I18n.t('project_resource_sidebar_title')}
          {/* Support soon, so stay tuned. */}
          {FLAGS['bot.automation.dependency_tree'] ? (
            <>
              <Button
                size="small"
                icon={<IconCozBinding />}
                color="primary"
                disabled={!workflowResource?.length}
                onClick={() => setModalVisible(true)}
              >
                {I18n.t('reference_graph_entry_button')}
              </Button>
              {modalVisible ? (
                <Suspense fallback={null}>
                  <ResourceTreeModal
                    modalVisible={modalVisible}
                    setModalVisible={setModalVisible}
                  />
                </Suspense>
              ) : null}
            </>
          ) : null}
        </div>
        {hideExpand ? null : (
          <IconButton
            data-testid="project-expand-button"
            icon={<IconCozSideExpand className="coz-fg-primary" />}
            color="secondary"
            size="small"
            onClick={handleExpand}
          />
        )}
      </div>
      <div
        className={styles['resource-list-wrapper']}
        style={{ height: `calc(100% - ${HEADER_HEIGHT}px)` }}
      >
        <ResourceList idPrefix={idPrefix} />
      </div>
      <div
        className={classnames(styles['resize-handle'], {
          [styles.dragging]: isDragging,
        })}
        title="拖拽调整宽度（双击恢复默认）"
        onMouseDown={handleResizeStart}
        onDoubleClick={handleResizeReset}
      />
    </div>
  );
};
export const PrimarySidebar = withQueryClient(PrimarySidebarCore);
