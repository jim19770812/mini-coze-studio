# mini-coze-studio
在Coze-Studio基础上做了一些精简

1. 移除了elasticsearch，etcd，milvus，nsqd，只保留了coze-server, coze-web, redis, mysql
2. 移除了大量的组件，只保留了选择器，变量聚合，循环，批处理，代码，输入，输出，文本处理，注释，工作流，插件
3. 摆脱了对mysql的sql依赖，全部改用GORM实现，这样便于从mysql迁移到别的数据库
4. 增加了流程导入导出
5. 移除了基于yaml的全局插件机制，改成了发布后就成为全局插件
6. 修改了组件、流程、变量名字的长度限制，统一改成255长度
7. 修改了组件、插件的超时时间上限，最多3600秒
8. 移除了智能体
9. 移除了会话流

最佳实践
1. 自己实现一个http服务，实现大模型调用，llm-wiki，知识图谱之类的服务，通过插件注册到mini-coze-studio
2. 流程保持轻量，只负责大模型流程编排能力。
3. 在自己写的skills里可以通过http调用mini-coze-studio服务
