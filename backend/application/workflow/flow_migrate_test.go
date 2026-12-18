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

package workflow

import (
	"archive/zip"
	"bytes"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestParseCanvasRefs(t *testing.T) {
	canvas := `{
		"nodes": [
			{
				"type": "9",
				"data": { "inputs": { "workflowId": "111222333" } }
			},
			{
				"type": "21",
				"blocks": [
					{
						"type": "9",
						"data": { "inputs": { "workflowId": "444555666" } }
					},
					{
						"type": "3",
						"data": {
							"inputs": {
								"inputParameters": [
									{
										"input": {
											"value": {
												"type": "ref",
												"content": {
													"source": "global_variable_app",
													"path": ["api_token"]
												}
											}
										}
									}
								]
							}
						}
					}
				]
			}
		]
	}`

	subIDs, vars := parseCanvasRefs(canvas)
	require.Equal(t, []int64{111222333, 444555666}, subIDs)
	require.Equal(t, []string{"api_token"}, vars)
}

func TestParseImportFlowsZip(t *testing.T) {
	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	fw, err := zw.Create("flows.json")
	require.NoError(t, err)
	_, err = fw.Write([]byte(`{"version":"1","workflows":[{"id":"123","name":"demo","canvas":"{}"}]}`))
	require.NoError(t, err)
	require.NoError(t, zw.Close())

	pkg, err := ParseImportFlowsFile("coze_flows.zip", buf.Bytes())
	require.NoError(t, err)
	require.Len(t, pkg.Workflows, 1)
	require.Equal(t, "demo", pkg.Workflows[0].Name)
}
