# 管理后台 UI 与定时任务设计

## 页面形态

采用 **Layui Admin 框体布局**（`layui-layout-admin` + CDN Layui 2.13.9）：顶栏 + 左侧 `layui-nav-tree` + 主体 iframe + 底栏。

```text
┌────────────────────────────────────────────────────┐
│ layui-header  logo · 当前页 · 健康检查               │
├──────────┬─────────────────────────────────────────┤
│ layui-   │ crumb                                   │
│ side     ├─────────────────────────────────────────┤
│ PDF设计器│ iframe：designer / tasks                 │
│ 定时任务 │                                         │
├──────────┴─────────────────────────────────────────┤
│ layui-footer                                       │
└────────────────────────────────────────────────────┘
```

| 菜单 | 路由 | 职责 |
|------|------|------|
| PDF 设计器 | `/#/designer` | 拖拽版式、组件、**数据 binding**；保存模板到 MySQL |
| 定时任务 | `/#/tasks` | 列表/新增/编辑任务：关联模板、cron、启用、投递；**不**改版式 |

入口：`http://127.0.0.1:8080/`。内页也统一 Layui 卡片/表单/按钮风格。
## 定时任务（MySQL 预制）

表：`tasks`（已有）。每条任务至少：

| 字段 | 含义 |
|------|------|
| `id` / `name` | 标识与显示名 |
| `template_id` | 关联 PDF 模板 |
| `cron_expr` | 触发时间（标准 cron，5 或 6 段） |
| `enabled` | 是否参与调度 |
| `delivery_json` | 投递配置（如 email） |
| `data_source_id` | 可选；空则后续用默认/手工载荷 |

**预置**：库里可先有若干 `enabled=0` 的示例任务，后台「定时任务」页能看到、能改时间、能新增。

**运行时**：进程启动后 `schedule` 模块从 MySQL 加载 `enabled=1` 的任务注册到 cron；配置变更后支持重新加载。触发时写 `task_runs`，再走「取数 → 渲染 → 投递」（渲染/投递可先占位）。

## 代码边界

| 包 | 职责 |
|----|------|
| `internal/task` | Task CRUD、ListEnabled |
| `internal/schedule` | cron 注册、触发、写 Run、调用 Runner |
| `internal/schedule.Runner` | 接口：`Run(ctx, task) error`（先 stub，后接 render/delivery） |
| `web/static/app.html` | 左侧菜单壳 |
| `web/static/designer.html` / `tasks.html` | 内容页（可 embed） |
