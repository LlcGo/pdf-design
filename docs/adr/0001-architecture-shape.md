# Web 设计器 + Go 渲染与编排

设计器跑在浏览器；Go 负责模板存储、绑定解析、PDF 渲染、数据源、定时任务与投递。后端用 **ioc-golang** 做依赖注入，把 `render` / `datasource` / `delivery` / `schedule` 做成可替换适配，避免在 handler 里 new 具体实现。

**Considered Options**: 纯 Go 桌面端（拖拽生态弱）；纯前端出 PDF（定时任务与投递仍要后端）。选 Web+Go 兼顾编辑体验与自动化。

**Status**: accepted
