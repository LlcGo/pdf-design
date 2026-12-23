# PDF 设计器 — 设计总览（v1）

个人自用的 Web 应用：PDF 设计器拖拽排版；任务设计器把模板绑到数据源与定时投递。持久化用本地 MySQL，进程启动时必须连上库。

## 已定范围

| 项 | 决定 |
|----|------|
| 使用者 | 本人 |
| 客户端 | 管理后台壳 **`/`**（左菜单）：PDF 设计器 · 定时任务；详见 [ADMIN-UI.md](./ADMIN-UI.md) |
| 存储 | 本地 **MySQL**；启动时连接并 ping，失败则退出 |
| 纸张 | A4 竖版，多页 |
| 图表 | 柱状图、折线图、饼图 |
| 列表 | 要，可绑数组字段 |
| 数据 | 组件级 **Binding**；渲染时注入 **Data Payload** |
| 自动化 | **Task**：模板 + 数据源 + 投递 + cron → 取数 → 渲染 → 投递 |
| 后端 | Go；依赖注入按 **ioc-golang**（若「grazeme.ioc」另有所指再改） |
| 非目标（v1） | 协同编辑、权限体系、插件市场、非 A4、复杂打印驱动 |

## 核心闭环

```text
PDF 设计器 ──保存──► Template（MySQL）
                          ▲
任务设计器 ──配置──► Task ─┘ 引用 template_id
                     │
                     │ cron / 手动触发
                     ▼
              Data Source → Payload
                     ▼
              Render(Template, Payload) → PDF
                     ▼
              Delivery + 写入 Run 记录
```

## 两个设计器如何对接

| | PDF 设计器 | 任务设计器 |
|--|------------|------------|
| 管什么 | 版式、组件、binding 路径 | 选哪份模板、何时跑、数据从哪来、发给谁 |
| 不做什么 | 不配 cron / 邮件 | 不拖拽改版式 |
| 对接键 | 产出 `templates.id` | Task 上保存 `template_id`；可跳转打开该模板 |

## 模块切分（deep modules）

| 模块 | 小接口（意图） | 藏在里面的事 |
|------|----------------|--------------|
| `db` | 启动时提供已 ping 的 `*sql.DB` | DSN、池参数、迁移 |
| `template` | 存取模板 | MySQL CRUD、JSON 校验 |
| `task` | 存取 Task、列 Run | 与 template_id 外键语义 |
| `binding` | 按绑定从 Payload 取值 | 点分路径、缺字段兜底 |
| `render` | `Render(template, payload) []byte` | 排版、图表、字体 |
| `datasource` | `Fetch(ctx) (payload, error)` | HTTP / 静态 JSON / MySQL 查询 |
| `delivery` | `Send(ctx, pdf, meta) error` | 邮件等 |
| `schedule` | 加载启用中的 Task 并触发 | cron、重试、写 Run |
| `api` | HTTP | 给两个设计器用的 REST |
| `designer` / `task-designer` | 前端 | 画布 vs 任务表单 |

**Seam**：`render` 不认邮件；`task` 不画 PDF；PDF 设计器不写 cron。

## 模板 JSON（示意）

```json
{
  "id": "tpl_sales_weekly",
  "pageSize": "A4",
  "orientation": "portrait",
  "pages": [
    {
      "components": [
        {
          "id": "c1",
          "type": "text",
          "frame": { "x": 40, "y": 40, "w": 500, "h": 32 },
          "props": { "fontSize": 18 },
          "binding": { "text": "meta.title" }
        },
        {
          "id": "c2",
          "type": "chart",
          "frame": { "x": 40, "y": 100, "w": 500, "h": 280 },
          "props": { "chartType": "bar" },
          "binding": { "labels": "sales.labels", "series": "sales.series" }
        },
        {
          "id": "c3",
          "type": "list",
          "frame": { "x": 40, "y": 400, "w": 500, "h": 300 },
          "props": { "columns": ["name", "amount"] },
          "binding": { "rows": "sales.items" }
        },
        {
          "id": "c4",
          "type": "pageNumber",
          "frame": { "x": 260, "y": 800, "w": 80, "h": 20 },
          "props": { "format": "{page} / {pages}" }
        }
      ]
    }
  ]
}
```

坐标单位：**pt**（与 PDF 一致），画布按 A4（595×842 pt）显示并可缩放。

## 数据填充（v1）

1. PDF 设计器：属性面板填 binding 路径。  
2. 预览/导出：贴 JSON，或选 Data Source 试跑。  
3. 任务设计器：Task 绑定 Data Source；触发时 `Fetch` → `Render` → `Send`，并记 Run。

## 设计器体验（v1）

**PDF 设计器**：左组件库 · 中多页画布（拖拽/对齐）· 右属性面板 · 顶栏保存/预览/导出。

**任务设计器**：任务列表；编辑页选择模板、cron、数据源、投递目标；支持「打开 PDF 设计器」跳转；手动「立即执行」。

## 建议实现顺序（竖切）

1. **MySQL 连接 + 表结构 + 启动 fail-fast**（本步）  
2. 模板 CRUD API + 任务 CRUD API（对接 `template_id`）  
3. PDF 设计器最小画布（回显/保存）  
4. 任务设计器最小表单（选模板、存 Task）  
5. `render` 文本+页码 → PDF  
6. 列表 + 三种图表 + binding  
7. Data Source + Schedule 触发 + Delivery + Run 记录  

## 相关 ADR

- [0001 架构形态](./adr/0001-architecture-shape.md)
- [0002 文档模型与绑定](./adr/0002-document-and-binding.md)
- [0003 定时任务与投递](./adr/0003-schedule-delivery.md)
- [0004 MySQL 与任务设计器](./adr/0004-mysql-and-task-designer.md)
- [0005 管理后台左菜单壳](./adr/0005-admin-shell.md)
- [ADMIN-UI 详细设计](./ADMIN-UI.md)
