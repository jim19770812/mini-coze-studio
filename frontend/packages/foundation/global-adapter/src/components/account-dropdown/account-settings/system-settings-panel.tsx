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

import { useEffect, useState } from 'react';

import {
  Button,
  InputNumber,
  Space,
  Spin,
  Toast,
  Typography,
} from '@coze-arch/coze-design';

const DEFAULT_RETENTION_DAYS = 7;
const MIN_RETENTION_DAYS = 1;
const MAX_RETENTION_DAYS = 3650;

const DEFAULT_LOCK_TTL_SECONDS = 2;
const DEFAULT_POLL_INTERVAL_SECONDS = 3;
const MIN_COLLAB_SECONDS = 1;
const MAX_COLLAB_SECONDS = 60;

export const SystemSettingsPanel = () => {
  const [retentionDays, setRetentionDays] = useState<number>(
    DEFAULT_RETENTION_DAYS,
  );
  const [lockTTLSeconds, setLockTTLSeconds] = useState<number>(
    DEFAULT_LOCK_TTL_SECONDS,
  );
  const [pollIntervalSeconds, setPollIntervalSeconds] = useState<number>(
    DEFAULT_POLL_INTERVAL_SECONDS,
  );
  const [loading, setLoading] = useState<boolean>(true);
  const [saving, setSaving] = useState<boolean>(false);

  useEffect(() => {
    let cancelled = false;
    const fetchConfig = async () => {
      setLoading(true);
      try {
        const [retResp, collabResp] = await Promise.all([
          fetch('/api/admin/config/execution_retention/get', {
            method: 'GET',
            credentials: 'include',
          }),
          fetch('/api/admin/config/collab/get', {
            method: 'GET',
            credentials: 'include',
          }),
        ]);
        const [retResult, collabResult] = await Promise.all([
          retResp.json(),
          collabResp.json(),
        ]);
        if (!cancelled && retResp.ok && retResult?.code === 0) {
          const days = Number(retResult?.data?.retention_days);
          if (Number.isInteger(days) && days >= MIN_RETENTION_DAYS) {
            setRetentionDays(days);
          }
        }
        if (!cancelled && collabResp.ok && collabResult?.code === 0) {
          const ttl = Number(collabResult?.data?.workflow_lock_ttl_seconds);
          if (
            Number.isInteger(ttl) &&
            ttl >= MIN_COLLAB_SECONDS &&
            ttl <= MAX_COLLAB_SECONDS
          ) {
            setLockTTLSeconds(ttl);
          }
          const poll = Number(collabResult?.data?.collab_poll_interval_seconds);
          if (
            Number.isInteger(poll) &&
            poll >= MIN_COLLAB_SECONDS &&
            poll <= MAX_COLLAB_SECONDS
          ) {
            setPollIntervalSeconds(poll);
          }
        }
      } catch (err) {
        if (!cancelled) {
          Toast.error(err instanceof Error ? err.message : '获取系统设置失败');
        }
      } finally {
        if (!cancelled) {
          setLoading(false);
        }
      }
    };
    fetchConfig();
    return () => {
      cancelled = true;
    };
  }, []);

  const handleSave = async () => {
    if (
      !Number.isInteger(retentionDays) ||
      retentionDays < MIN_RETENTION_DAYS ||
      retentionDays > MAX_RETENTION_DAYS
    ) {
      Toast.error(
        `保存天数需为 ${MIN_RETENTION_DAYS} 至 ${MAX_RETENTION_DAYS} 之间的整数`,
      );
      return;
    }
    if (
      !Number.isInteger(lockTTLSeconds) ||
      lockTTLSeconds < MIN_COLLAB_SECONDS ||
      lockTTLSeconds > MAX_COLLAB_SECONDS
    ) {
      Toast.error(
        `流程锁有效期需为 ${MIN_COLLAB_SECONDS} 至 ${MAX_COLLAB_SECONDS} 之间的整数`,
      );
      return;
    }
    if (
      !Number.isInteger(pollIntervalSeconds) ||
      pollIntervalSeconds < MIN_COLLAB_SECONDS ||
      pollIntervalSeconds > MAX_COLLAB_SECONDS
    ) {
      Toast.error(
        `轮询间隔需为 ${MIN_COLLAB_SECONDS} 至 ${MAX_COLLAB_SECONDS} 之间的整数`,
      );
      return;
    }

    setSaving(true);
    try {
      const [retResp, collabResp] = await Promise.all([
        fetch('/api/admin/config/execution_retention/save', {
          method: 'POST',
          credentials: 'include',
          headers: {
            'Content-Type': 'application/json',
          },
          body: JSON.stringify({ retention_days: retentionDays }),
        }),
        fetch('/api/admin/config/collab/save', {
          method: 'POST',
          credentials: 'include',
          headers: {
            'Content-Type': 'application/json',
          },
          body: JSON.stringify({
            workflow_lock_ttl_seconds: lockTTLSeconds,
            collab_poll_interval_seconds: pollIntervalSeconds,
          }),
        }),
      ]);
      const [retResult, collabResult] = await Promise.all([
        retResp.json(),
        collabResp.json(),
      ]);
      if (!retResp.ok || retResult?.code !== 0) {
        Toast.error(retResult?.msg || '保存失败');
        return;
      }
      if (!collabResp.ok || collabResult?.code !== 0) {
        Toast.error(collabResult?.msg || '保存协作设置失败');
        return;
      }
      Toast.success('保存成功');
    } catch (err) {
      Toast.error(err instanceof Error ? err.message : '保存失败');
    } finally {
      setSaving(false);
    }
  };

  if (loading) {
    return (
      <div className="flex items-center justify-center h-[200px]">
        <Spin />
      </div>
    );
  }

  return (
    <Space vertical align="start" spacing={16} className="w-full pt-[8px]">
      <Space vertical align="start" spacing={8}>
        <Typography.Text strong>执行记录保存天数</Typography.Text>
        <Space spacing={8} align="center">
          <InputNumber
            min={MIN_RETENTION_DAYS}
            max={MAX_RETENTION_DAYS}
            precision={0}
            value={retentionDays}
            style={{ width: 160 }}
            onChange={val => {
              if (typeof val === 'number') {
                setRetentionDays(val);
              }
            }}
          />
          <Typography.Text type="secondary">天</Typography.Text>
        </Space>
        <Typography.Text type="tertiary" size="small">
          超过设定天数的节点执行记录与工作流执行记录将由后台定时任务每小时自动清理（默认保留
          7 天，范围 1~3650 天）。
        </Typography.Text>
      </Space>
      <Space vertical align="start" spacing={8}>
        <Typography.Text strong>流程锁有效期（Redis SETNX）</Typography.Text>
        <Space spacing={8} align="center">
          <InputNumber
            min={MIN_COLLAB_SECONDS}
            max={MAX_COLLAB_SECONDS}
            precision={0}
            value={lockTTLSeconds}
            style={{ width: 160 }}
            onChange={val => {
              if (typeof val === 'number') {
                setLockTTLSeconds(val);
              }
            }}
          />
          <Typography.Text type="secondary">秒</Typography.Text>
        </Space>
        <Typography.Text type="tertiary" size="small">
          用户打开流程后每秒续期一次 Redis 锁，异常断开后超过该时间自动解锁（默认 2 秒，范围 1~60 秒）。
        </Typography.Text>
      </Space>
      <Space vertical align="start" spacing={8}>
        <Typography.Text strong>协作状态轮询间隔</Typography.Text>
        <Space spacing={8} align="center">
          <InputNumber
            min={MIN_COLLAB_SECONDS}
            max={MAX_COLLAB_SECONDS}
            precision={0}
            value={pollIntervalSeconds}
            style={{ width: 160 }}
            onChange={val => {
              if (typeof val === 'number') {
                setPollIntervalSeconds(val);
              }
            }}
          />
          <Typography.Text type="secondary">秒</Typography.Text>
        </Space>
        <Typography.Text type="tertiary" size="small">
          应用详情页定期轮询流程锁定状态与协作用户列表的时间间隔（默认 3 秒，范围 1~60 秒）。
        </Typography.Text>
      </Space>
      <Button theme="solid" type="primary" loading={saving} onClick={handleSave}>
        保存
      </Button>
    </Space>
  );
};
