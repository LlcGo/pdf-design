# 本地 MySQL 持久化 + 任务设计器对接 PDF

进程启动时连接本地 MySQL，连不上则启动失败（fail-fast）。模板、任务、数据源配置、执行记录都落库。另做 **Task Designer** Web 页：选模板、配数据源/投递/cron，与 PDF 设计器通过 `template_id` 对接，两边不共用画布。

**Considered Options**: 仅文件存 JSON（定时与历史难管）；SQLite（你已明确要本地 MySQL）。

**Status**: accepted
