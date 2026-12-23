# PDF 设计器 — 设计总览（v1）

个人自用的 Web PDF 设计器：在浏览器里拖拽排版，保存模板；模板可绑数据源与定时任务，到点渲染 PDF 并投递。

## 已定范围

| 项 | 决定 |
|----|------|
| 使用者 | 本人 |
| 客户端 | Web 设计器（拖拽、对齐、组件库、属性面板、页码） |
| 纸张 | A4 竖版，多页 |
| 图表 | 柱状图、折线图、饼图 |
| 列表 | 要，可绑数组字段 |
| 数据 | 组件级 **Binding**；渲染时注入 **Data Payload** |
| 自动化 | 模板可绑 **Schedule**：取数 → 渲染 → **Delivery** |
| 后端 | Go；依赖注入按 **ioc-golang**（若「grazeme.ioc」另有所指再改） |
| 非目标（v1） | 协同编辑、权限体系、插件市场、非 A4、复杂打印驱动 |

## 核心闭环

```text
设计器保存 Template
       │
       ├─ 手动：预览 / 导出（贴一份 Payload 或选 Data Source）
       │
       └─ Schedule：cron 触发
              → Data Source 取 Payload
              → Render(Template, Payload) → PDF
              → Delivery（如邮件）
```

## 模块切分（deep modules）

对外只暴露小接口，复杂逻辑藏在实现里。

| 模块 | 小接口（意图） | 藏在里面的事 |
|------|----------------|--------------|
| `template` | 存取模板 JSON | 校验、版本、页/组件树 |
| `binding` | 按绑定从 Payload 取值 | JSONPath、缺字段、类型兜底 |
| `render` | `Render(template, payload) []byte` | 排版、图表栅格化、字体、分页 |
| `datasource` | `Fetch(ctx) (payload, error)` | HTTP/静态 JSON 等适配 |
| `delivery` | `Send(ctx, pdf, meta) error` | 邮件等适配 |
| `schedule` | 注册/触发作业 | cron、失败重试、与上三者编排 |
| `api` | HTTP 给设计器 | CRUD 模板、预览、作业配置 |
| `designer`（前端） | 画布编辑体验 | 拖拽、对齐吸附、属性面板 |

**Seam 原则**：`render` 不认识邮件；`schedule` 不画 PDF；`designer` 只读写模板 JSON + 调预览 API。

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

坐标单位：**pt**（与 PDF 一致），设计器按 A4（595×842 pt）显示并可缩放。

## 数据填充（v1 选定）

采用 **字段绑定**，不用「整页替换」：

1. 设计时：属性面板为组件填写 binding 路径（点分路径，相对 Payload 根）。
2. 预览/导出：上传或粘贴一份 JSON Payload；或选择已配置的 Data Source 试跑。
3. 定时任务：Schedule 绑定 Data Source，触发时自动 `Fetch` → `Render` → `Send`。

缺字段时：文本显示空串；图表/列表显示空状态，不中断整份 PDF（错误写入任务日志）。

## 设计器体验（v1）

- 左：组件库（文本、列表、柱/折/饼、页码、图片占位）
- 中：多页 A4 画布，拖拽、多选、基础对齐/吸附
- 右：属性面板（几何、样式、binding、图表类型）
- 顶：保存、预览、导出 PDF、作业配置入口

## 建议实现顺序（竖切）

1. 模板 JSON schema + 存取 API + 前端只读画布回显  
2. 拖拽放置 + 属性面板 + 保存  
3. `render`：文本 + 页码 → PDF  
4. 列表 + 三种图表 + binding  
5. 预览/导出带 Payload  
6. Data Source（先静态 JSON / HTTP GET）  
7. Schedule + Delivery（先邮件）  

## 相关 ADR

- [0001 架构形态](./adr/0001-architecture-shape.md)
- [0002 文档模型与绑定](./adr/0002-document-and-binding.md)
- [0003 定时任务与投递](./adr/0003-schedule-delivery.md)
