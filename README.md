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
- [打包与部署](#打包与部署)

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

## 打包与部署

### 1. 环境要求

- **基础运行环境**：Docker >= 20.10、Docker Compose v2（推荐至少 2 核 4GB 内存）。
- **本地增量构建前端（可选）**：Node.js >= 22。

部署完成后仅运行 4 个轻量容器，首次启动后端时会由 GORM 自动建表与初始化数据，无需手工执行 SQL 脚本：

| 容器名 | 镜像 | 说明 |
| --- | --- | --- |
| `mini-coze-mysql` | `mysql:8.4.5` | 业务数据持久化（可通过 `DB_TYPE` 切换 PostgreSQL / SQLite） |
| `mini-coze-redis` | `redis:8.0.0-alpine` | 缓存与多人协作流程锁 |
| `mini-coze-server` | `jim19770812/mini-coze-studio-server:<version>` | Go 后端服务及代码组件沙箱（Deno / Python），版本号读取自根目录 `.version`（当前为 `1.0`） |
| `mini-coze-web` | `jim19770812/mini-coze-studio-web:<version>` | Nginx 前端静态资源与 API 反向代理，版本号读取自根目录 `.version`（当前为 `1.0`） |

### 2. 准备环境变量

在项目根目录复制环境变量模板：

```bash
cp docker/.env.example docker/.env
```

按需修改 `docker/.env` 中的关键配置：

- `WEB_LISTEN_ADDR`：Web 访问监听地址，默认 `127.0.0.1:8888`；如需服务器远程/局域网访问，改为 `0.0.0.0:8888`（若同一宿主机同时部署原版 Coze-Studio，可将宿主机端口改为其他端口如 `0.0.0.0:8890`，避免端口冲突）。
- `DB_TYPE` / `DB_DSN` / `MYSQL_*`：数据库配置，默认使用 `docker-compose.yml` 内置 MySQL（`DB_TYPE="mysql"`）；如需对接外部 MySQL、PostgreSQL 或 SQLite，可修改 `DB_TYPE` 与 `DB_DSN`。
- `REDIS_ADDR` / `REDIS_PASSWORD`：Redis 连接地址与密码，默认连接内置 `redis:6379`。
- `PLUGIN_AES_AUTH_SECRET` / `PLUGIN_AES_STATE_SECRET` / `PLUGIN_AES_OAUTH_TOKEN_SECRET`：插件加密密钥（必须为 16、24 或 32 字节），生产环境建议替换为自定义随机值。
- `DISABLE_USER_REGISTRATION` / `ALLOW_REGISTRATION_EMAIL`：按需限制用户注册。

### 3. 构建 Docker 镜像

在项目根目录分别构建后端和前端镜像。镜像版本号统一维护在根目录的 `.version` 文件中（当前为 `1.0`），构建前先加载该文件。

#### 3.1 构建后端镜像

```bash
VERSION=$(tr -d '[:space:]' < .version)
docker build --build-arg VERSION=${VERSION} -f backend/Dockerfile -t jim19770812/mini-coze-studio-server:${VERSION} .
```

> 说明：`backend/Dockerfile` 默认使用阿里云镜像源（Alpine APK 与 `GOPROXY`），内含 Go 服务二进制文件以及代码组件所需的 Deno Pyodide 沙箱与 Python 虚拟环境。

#### 3.2 构建前端镜像

**方式一：纯 Docker 构建（无需本地安装 Node.js）**

```bash
VERSION=$(tr -d '[:space:]' < .version)
docker build --build-arg VERSION=${VERSION} -f frontend/Dockerfile -t jim19770812/mini-coze-studio-web:${VERSION} .
```

**方式二：本地 Rush 增量构建 + 打包 Nginx 镜像（推荐，日常迭代更快）**

```bash
VERSION=$(tr -d '[:space:]' < .version)

# 首次构建前安装依赖（后续只需执行 build）
node common/scripts/install-run-rush.js update

# 构建前端产物（输出至 frontend/apps/coze-studio/dist）
node common/scripts/install-run-rush.js build -t @coze-studio/app

# 将静态产物打包为 Nginx 镜像
docker build --build-arg VERSION=${VERSION} -t jim19770812/mini-coze-studio-web:${VERSION} -f - frontend/apps/coze-studio/dist <<'EOF'
FROM nginx:1.25-alpine
ARG VERSION=1.0
LABEL org.opencontainers.image.title="mini-coze-studio-web" \
      org.opencontainers.image.version="${VERSION}" \
      org.opencontainers.image.vendor="jim19770812" \
      org.opencontainers.image.source="https://github.com/jim19770812/mini-coze-studio"
RUN sed -i 's/dl-cdn.alpinelinux.org/mirrors.aliyun.com/g' /etc/apk/repositories && \
    apk add --no-cache bash
COPY . /usr/share/nginx/html
EXPOSE 80
CMD ["nginx", "-g", "daemon off;"]
EOF
```

### 4. 启动与验证

使用 Docker Compose 加载 `.version` 中的版本号启动全部服务：

```bash
IMAGE_TAG=$(tr -d '[:space:]' < .version) docker compose -f docker/docker-compose.yml --env-file docker/.env up -d
# 或者直接使用 Makefile 快捷命令（自动读取 .version）：
# make web
```

检查容器运行状态与后端日志：

```bash
docker compose -f docker/docker-compose.yml --env-file docker/.env ps
docker logs -f mini-coze-server
```

待 `mini-coze-mysql` 与 `mini-coze-redis` 状态变为 `healthy` 且 `mini-coze-server` 启动完成后，浏览器访问：

- 本地访问：`http://localhost:8888`
- 远程访问：`http://<服务器IP>:8888`（需确保 `docker/.env` 中 `WEB_LISTEN_ADDR="0.0.0.0:8888"`）

### 5. 日常更新与离线迁移

**仅更新后端或前端容器：**

```bash
# 重新打包对应镜像后，仅重建变更的服务
IMAGE_TAG=$(tr -d '[:space:]' < .version) docker compose -f docker/docker-compose.yml --env-file docker/.env up -d --force-recreate coze-server
IMAGE_TAG=$(tr -d '[:space:]' < .version) docker compose -f docker/docker-compose.yml --env-file docker/.env up -d --force-recreate coze-web
```

**停止服务：**

```bash
docker compose -f docker/docker-compose.yml --env-file docker/.env down
```

**离线环境部署（导出 / 导入镜像）：**

```bash
# 在构建机导出镜像
VERSION=$(tr -d '[:space:]' < .version)
docker save -o mini-coze-images-${VERSION}.tar \
  jim19770812/mini-coze-studio-server:${VERSION} \
  jim19770812/mini-coze-studio-web:${VERSION} \
  mysql:8.4.5 \
  redis:8.0.0-alpine

# 在目标服务器导入镜像并启动
VERSION=$(tr -d '[:space:]' < .version)
docker load -i mini-coze-images-${VERSION}.tar
IMAGE_TAG=${VERSION} docker compose -f docker/docker-compose.yml --env-file docker/.env up -d
```

**持久化数据目录说明（升级或备份时请保留）：**

- `docker/data/mysql`：MySQL 数据文件
- `docker/data/bitnami/redis`：Redis 数据目录
- `docker/volumes/storage`：本地上传文件与图标存储
- `docker/.env`、`docker/nginx/`、`backend/conf/`：环境、Nginx 代理与服务端配置
