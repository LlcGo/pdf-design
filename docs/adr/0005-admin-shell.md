# 管理后台左菜单壳

入口统一为 `/`：左侧菜单切换「PDF 设计器」与「定时任务」，主区 iframe 加载对应页（`embed=1`）。定时任务存在 MySQL，进程内 `schedule` 加载 `enabled=1` 的 cron；保存/删除后 Reload。渲染与投递仍由 Runner 接口后续接入。

**Status**: accepted
