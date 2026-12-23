# 模板绑定定时任务：取数 → 渲染 → 投递

一份已配置的模板可关联 Schedule：cron + Data Source + Delivery。触发时只编排三步，不把邮件或 HTTP 细节写进渲染器。v1 Delivery 先做邮件；Data Source 先做「静态 JSON 文件 / HTTP GET JSON」。

**Consequences**: 手动导出与定时投递共用同一 `Render` 接口；失败重试与告警落在 schedule 模块。

**Status**: accepted
