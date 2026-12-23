# 任务触发：取数 → 渲染 → 投递

持久化实体为 **Task**（见 glossary）；由任务设计器配置。触发时编排：Data Source → Render → Delivery，并写 **Run**。不把邮件或 HTTP 细节写进渲染器。v1 Delivery 先邮件；Data Source 先静态 JSON / HTTP GET，可扩 MySQL 查询。

**Consequences**: 手动导出与定时投递共用同一 `Render`；调度与重试在 `schedule` 模块。

**Status**: accepted
