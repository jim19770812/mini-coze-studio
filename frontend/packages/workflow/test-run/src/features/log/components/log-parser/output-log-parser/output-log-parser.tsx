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

import { isObject } from 'lodash-es';
import { type FlowNodeEntity } from '@flowgram-adapter/free-layout-editor';
import { StandardNodeType } from '@coze-workflow/base/types';
import { I18n } from '@coze-arch/i18n';
import { NodeExeStatus } from '@coze-arch/bot-api/workflow_api';
import { SegmentTab, Tag, Typography } from '@coze-arch/coze-design';

import { LogWrap } from '../log-wrap';
import { DataViewer } from '../../data-viewer';
import { type OutputLog } from '../../../types';
import { useOutputLog, TabValue } from './use-output-log';
import { SyncOutputToNode } from './sync-output-to-node';

import css from './output-log-parser.module.less';

const MockInfo: React.FC<{ log: OutputLog }> = ({ log }) => {
  const { mockInfo } = log;

  if (!mockInfo?.isHit) {
    return null;
  }
  return (
    <Tag size="mini" style={{ maxWidth: '100px' }}>
      <Typography.Text ellipsis={{ showTooltip: true }} size="small">
        {I18n.t('mockset')}:{mockInfo?.mockSetName}
      </Typography.Text>
    </Tag>
  );
};

export const OutputLogParser: React.FC<{
  log: OutputLog;
  node?: FlowNodeEntity;
  nodeStatus?: NodeExeStatus;
  onPreview?: (value: string, path: string[]) => void;
}> = ({ log, node, nodeStatus, onPreview }) => {
  const { showRawOutput, tab, data, options, setTab } = useOutputLog(log);

  const showCodeSync =
    node?.flowNodeType === StandardNodeType.Code &&
    nodeStatus === NodeExeStatus.Success &&
    isObject(log.rawOutput?.data);

  const isFinished =
    nodeStatus === NodeExeStatus.Success || nodeStatus === NodeExeStatus.Fail;

  return (
    <LogWrap
      label={log.label}
      source={data}
      copyTooltip={log.copyTooltip}
      labelExtra={<MockInfo log={log} />}
      extra={
        <div className={css.extra}>
          {showCodeSync ? (
            <SyncOutputToNode
              node={node}
              output={log.rawOutput?.data as object}
            />
          ) : null}
        </div>
      }
    >
      <div className={css['output-log']}>
        {showRawOutput ? (
          <SegmentTab
            size="small"
            value={tab}
            onChange={e => {
              setTab(e.target.value);
            }}
          >
            {options.map(i => (
              <SegmentTab.Tab value={i.value}>
                <span className={css.tab}>
                  {i.label}
                </span>
              </SegmentTab.Tab>
            ))}
          </SegmentTab>
        ) : null}
        <DataViewer
          data={data}
          mdPreview={isFinished}
          onPreview={onPreview}
          className="!min-h-[100px]"
        />
      </div>
    </LogWrap>
  );
};
