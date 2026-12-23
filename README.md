# mini-coze-studio

## Coze-Studio的问题
1. [Coze-Studio]:https://github.com/coze-dev/coze-studio 太臃肿，一大堆服务占用较多资源，实际在
2. Coze-Studio的定位更像是个支持AI的低代码平台，但又做的不到位
3. 实际要在企业项目中落地仍然要写很多插件来配合coze-studio来使用
4. 组件执行超时时间太短，长时间执行的任务会超时
5. 不太适用企业场景，比如mysql不符合信创要求，要换掉但coze-studio对mysql依赖的较重

## mini-coze-studio设计思想

1. 专门针对企业场景设计，砍掉了不常用的冗杂功能，只保留了基础的流程编排能力，让产品成为一个单纯的流程编排工具，至于大模型能力，llm-wiki，知识库等功能，需要配合你自己的HTTP组件服务一起使用

2. 新的定位：轻量的流程可视化编排工具，只关注流程的串行、并行、等待和数据的流转

3. Coze自带的大模型能力比较弱给砍掉了（数据库、知识库也是如此），需要你自己开发一个提供大模型执行能力的HTTP组件服务注册到mini-coze-studio里作为自定义组件使用

   ![Image](/data/work/opensources/coze-studio-0.5.1/images/img_2026-12-23 21-45-19.png)
   

## 在Coze-Studio基础上做的修改
1. 移除了elasticsearch，etcd，milvus，nsqd，只保留了coze-server, coze-web, redis和mysql
2. 移除了大量的组件，只保留了选择器，变量聚合，循环，批处理，代码，输入，输出，文本处理，注释，工作流，插件
3. 摆脱了对mysql的sql依赖，初始化功能全部改用GORM实现，这样方便切换到其它的数据库（例如postgresql，sqllite等）
4. 移除了基于yaml的全局插件机制，发布插件就自动成为全局插件
5. 移除了智能体，鸡肋功能用不着
6. 移除了对话流，鸡肋功能用不着
7. 移除了提示词，提示词直接写在流程里就可以了
8. 移除了变量，全用参数传递就可以了
9. 修改了组件、流程、变量名字的长度限制，统一改成255长度
10. 修改了流程列表使用鼠标调整宽度，这样可以更好的显示名字较长的流程
19. 修改了组件、插件的超时时间上限，最多3600秒，执行长任务不会超时了
11. 修改了代码组件传递超长参数会报错Arguments too long的问题。现在可以大量使用代码组件来实现非标定制功能了
12. 增加了流程导入和导出
10. 增加了插件导入和导出
11. 增加了版本历史功能，支持把流程回退到任一已发布版本
13. 增加了多人协作能力，原来的Personal Space改成了支持协作的工作区，增加了用户管理和流程锁机制

## 界面截图

### App页
![Image](/data/work/opensources/coze-studio-0.5.1/images/img_2026-12-23 21-15-51.png)

### App卡片

![Image](/data/work/opensources/coze-studio-0.5.1/images/img_2026-12-23 21-15-24.png)

### 多人协作功能
![Image](/data/work/opensources/coze-studio-0.5.1/images/img_2026-12-23 21-18-56.png)

协作功能是全新增加功能，团队协作时非常有用

### 流程设计，流程导入和导出

![Image](/data/work/opensources/coze-studio-0.5.1/images/img_2026-12-23 21-19-49.png)

流程导入导出在部署到生产环境时很有用

### 插件管理，导入导出

![Image](/data/work/opensources/coze-studio-0.5.1/images/img_2026-12-23 21-20-21.png)

可以把你自研的HTTP组件服务注册为插件，注册后就可以在流程画布中添加你开发的插件了。同时提供了导入和导出功能，方便部署和迁移。

## 版本历史

![Image](/data/work/opensources/coze-studio-0.5.1/images/img_2026-12-23 22-02-52.png)

可以任意回退流程到某个已发布版本

## 为什么把大模型、知识库、数据库组件也砍掉了？

1. coze的大模型组件的功能太弱了，缺少企业场景下需要的关键功能，比如上下文共享，上下文压缩，推理日志等，这是企业核心能力，一般都是用自己写的，自己写可以实现更强的功能，也更符合企业需求场景。
2. Agent技术在持续迭代，平台和平台提供的能力要结隅才能保持平台的简洁，如果需要RAG这种落后技术，完全可以作为和大模型组件一样提供一个http服务来解决
3. 数据库功能要放在自己的应用程序里，而不要交由mini-coze-studio来实现

## 最佳实践

1. 自己开发一个mini-coze-studio专属的HTTP服务，实现大模型，llm-wiki等功能，并作为插件注册到mini-coze-studio
2. mini-coze-studio的流程保持轻量，只负责大模型流程编排功能，类似知识库、数据库读写、配置文件加载等能力要在你的应用程序里实现，不要用mini-coze-studio来做，注意mini-coze-studio并非一个低代码工具
3. 如果你要写skills，那可以在自己写的skills里可以通过http调用mini-coze-studio服务，而不是反过来由mini-coze-studio调用skills
