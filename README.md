# mini-coze-studio

[![GitHub stars](https://img.shields.io/github/stars/jim19770812/mini-coze-studio?style=social)](https://github.com/jim19770812/mini-coze-studio/stargazers)
[![GitHub forks](https://img.shields.io/github/forks/jim19770812/mini-coze-studio?style=social)](https://github.com/jim19770812/mini-coze-studio/network/members)
[![GitHub issues](https://img.shields.io/github/issues/jim19770812/mini-coze-studio)](https://github.com/jim19770812/mini-coze-studio/issues)

> 基于 [Coze-Studio](https://github.com/coze-dev/coze-studio) 精简改造的轻量级流程可视化编排工具，专注于企业场景下的流程编排与数据流转。

## 目录

- [设计思想](#设计思想)
- [Coze-Studio 存在的问题](#coze-studio-存在的问题)
- [在 Coze-Studio 基础上做的修改](#在-coze-studio-基础上做的修改)
- [界面截图](#界面截图)
- [版本历史](#版本历史)
- [为什么砍掉了大模型、知识库、数据库组件？](#为什么砍掉了大模型知识库数据库组件)
- [最佳实践](#最佳实践)

## 设计思想

1. **面向企业场景**：砍掉了不常用的冗杂功能，只保留基础的流程编排能力，让产品成为一个单纯的流程编排工具。至于大模型能力、llm-wiki、知识库等功能，需要配合你自己的 HTTP 组件服务一起使用。
2. **全新定位**：轻量的流程可视化编排工具，只关注流程的串行、并行、等待和数据的流转。
3. **能力解耦**：Coze 自带的大模型能力比较弱，已将其砍掉（数据库、知识库也是如此）。你需要自己开发一个提供大模型执行能力的 HTTP 组件服务，注册到 mini-coze-studio 中作为自定义组件使用。

![自定义 HTTP 组件服务示意](./images/custom-http-service.png)

## Coze-Studio 存在的问题

1. [Coze-Studio](https://github.com/coze-dev/coze-studio) 太臃肿，一大堆服务占用较多资源。
2. Coze-Studio 的定位更像是一个支持 AI 的低代码平台，但又做得不到位。
3. 实际要在企业项目中落地，仍然要写很多插件来配合 Coze-Studio 使用。
4. 组件执行超时时间太短，长时间执行的任务会超时。
5. 不太适用于企业场景。例如 MySQL 不符合信创要求，想要替换，但 Coze-Studio 对 MySQL 依赖较重。

## 在 Coze-Studio 基础上做的修改

1. 移除了 Elasticsearch、etcd、Milvus、NSQ，只保留了 coze-server、coze-web、Redis 和 MySQL。
2. 移除了大量组件，只保留了选择器、变量聚合、循环、批处理、代码、输入、输出、文本处理、注释、工作流、插件。
3. 摆脱了对 MySQL 的 SQL 依赖，初始化功能全部改用 GORM 实现，方便切换到其他数据库（例如 PostgreSQL、SQLite 等）。
4. 移除了基于 YAML 的全局插件机制，发布插件后自动成为全局插件。
5. 移除了智能体等鸡肋功能。
6. 移除了对话流等鸡肋功能。
7. 移除了提示词，提示词直接写在流程里即可。
8. 移除了变量，全部通过参数传递。
9. 修改了组件、流程、变量名字的长度限制，统一改为 255。
10. 流程列表支持使用鼠标调整列宽，更好地显示名字较长的流程。
11. 修改了组件、插件的超时时间上限，最多支持 3600 秒，执行长任务不再超时。
12. 修复了代码组件传递超长参数时报告 `Arguments too long` 的问题，现在可以大量使用代码组件来实现非标定制功能。
13. 增加了流程导入和导出功能。
14. 增加了插件导入和导出功能。
15. 增加了版本历史功能，支持将流程回退到任意已发布版本。
16. 增加了多人协作能力：原来的 Personal Space 改为支持协作的工作区，并增加了用户管理和流程锁机制。

## 界面截图

### App 页

![App 页](./images/app-page.png)

### App 卡片

![App 卡片](./images/app-cards.png)

### 多人协作功能

![多人协作功能](./images/collaboration.png)

协作功能是全新增加的功能，在团队协作时非常有用。

### 流程设计与导入导出

![流程设计与导入导出](./images/workflow-editor.png)

流程导入导出在部署到生产环境时很有用。

### 插件管理与导入导出

![插件管理与导入导出](./images/plugin-management.png)

可以把自研的 HTTP 组件服务注册为插件，注册后就可以在流程画布中添加自己开发的插件。同时提供了导入和导出功能，方便部署和迁移。

## 版本历史

![版本历史](./images/version-history.png)

可以将流程任意回退到某个已发布版本。

## 为什么砍掉了大模型、知识库、数据库等组件？

1. Coze 的大模型组件功能太弱，缺少企业场景下需要的关键功能，比如上下文共享、上下文压缩、推理日志等。这些都是企业的核心能力，一般都是自己实现，自己实现可以支持更强的功能，也更符合企业需求场景。
2. Agent 技术在持续迭代，平台与平台提供的能力需要解耦才能保持平台的简洁。如果需要 RAG 这类技术，完全可以像大模型组件一样，通过提供一个 HTTP 组件服务来解决。
3. 数据库功能应该放在自己的应用程序里，而不要交由 mini-coze-studio 来实现。
4. milvus和知识库已经过时了，如果需要可以在HTTP组件服务来解决。
5. 变量没啥用，让流程保持简单，状态由程序来保持，都通过参数传递就可以了。
6. 智能体没啥用，这功能目前一般用skills来解决
7. 对话流功能很鸡肋

## 最佳实践

1. 自己开发一个 mini-coze-studio 专属的 HTTP 服务，实现大模型、llm-wiki 等功能，并作为插件注册到 mini-coze-studio。
2. mini-coze-studio 的流程保持轻量，只负责大模型流程编排。类似知识库、数据库读写、配置文件加载等能力要在你的应用程序里实现，不要用 mini-coze-studio 来做。注意：mini-coze-studio 并非一个低代码工具。
3. 如果你要写 skills，可以在自己写的 skills 里通过 HTTP 调用 mini-coze-studio 服务，而不是反过来由 mini-coze-studio 调用 skills。
