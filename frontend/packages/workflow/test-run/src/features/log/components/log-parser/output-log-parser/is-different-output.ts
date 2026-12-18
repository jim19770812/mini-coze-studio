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

import { isEqual, isUndefined } from 'lodash-es';

import { type LogValueType } from '../../../types';

interface isDifferentOutputArgs {
  /** Node output */
  nodeOutput: LogValueType;
  /** raw output */
  rawOutput: LogValueType;
}

/**
 * General Node Output Decision
 */
const isDifferentCommonOutput = (args: isDifferentOutputArgs) => {
  const { nodeOutput, rawOutput } = args;
  /**
   * case1: rawOutput === undefined
   * You can directly return to the fake without comparison.
   */
  if (isUndefined(rawOutput)) {
    return false;
  }
  const nodeOutputType = typeof nodeOutput;
  const rawOutputType = typeof rawOutput;
  /** Case2: The two types are different */
  if (nodeOutputType !== rawOutputType) {
    return true;
  }
  /** Case4: Depth comparison */
  return !isEqual(nodeOutput, rawOutput);
};

/**
 * Fine determination of whether the node output and the original output are the same
 */
export const isDifferentOutput = (
  args: isDifferentOutputArgs,
): [boolean, any] => {
  /**
   * Possible nodeOutput values:
   * 1. undefined
   * 2. string
   * 3. Includes a custom field, reasoning_content, LogObjSpecialKey
   * 4. Include multiple custom fields
   * rawOutput possible values:
   * 1. undefined
   * 2. string
   * 4. Any object
   * 5. Arbitrary array
   */
  try {
    return [isDifferentCommonOutput(args), undefined];
  } catch (err) {
    /** This function will deeply analyze the log structure and do not rule out the possibility of abnormalities. */
    return [true, err];
  }
};
