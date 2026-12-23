# pdf-design

Web 端可视化配置 PDF 模板，绑定数据后按定时任务渲染并投递。本 glossary 只定义领域用语，不含实现细节。

## Language

**Template（模板）**:
一份可编辑、可保存的 PDF 版式定义，含页面与组件树；尚未注入运行时数据。
_Avoid_: 设计稿, 文档文件, layout（单独指几何时另说）

**Page（页面）**:
模板中的一页画布，固定为 A4 竖版；页内放置组件。
_Avoid_: slide, sheet

**Component（组件）**:
画布上可拖拽的一块内容单元（文本、列表、图表、页码、图片占位等）。
_Avoid_: widget, block, 控件（UI 控件另说）

**Chart（图表）**:
以系列数据绘制的可视化组件；第一版类型为柱状图、折线图、饼图。
_Avoid_: graph（易与节点图混淆）

**List（列表）**:
按行重复渲染的表格或条目组件，行数据来自绑定的数组字段。
_Avoid_: table（实现上可以是表，领域上统一叫列表）

**Property Panel（属性面板）**:
选中组件后编辑样式、绑定字段与图表选项的侧栏。
_Avoid_: inspector, settings（全局设置另说）

**Binding（绑定）**:
组件字段与数据载荷路径之间的对应关系（如 `sales.items`）。
_Avoid_: mapping, 映射表（除非指转换规则本身）

**Data Payload（数据载荷）**:
一次渲染时注入模板的结构化数据（JSON 对象）。
_Avoid_: dataset（数据源产物可叫载荷）, context

**Data Source（数据源）**:
按约定产出数据载荷的来源（手贴 JSON、HTTP、MySQL 查询等）。
_Avoid_: API（具体协议）, connector（实现角色）

**Render（渲染）**:
模板 + 数据载荷 → PDF 字节流的过程。
_Avoid_: export（面向用户的「导出」动作可包含渲染）, print

**Delivery（投递）**:
把已渲染的 PDF 发给目标（邮件等）；与渲染分离。
_Avoid_: send（口语可说发送，文档用投递）, notify

**Task（任务）**:
一条可保存的自动化配置：关联一份模板、一个数据源、一种投递方式，以及触发规则（如 cron）。
_Avoid_: job（运行时一次执行叫 Run）, Schedule（易与「调度器」混淆；持久化实体用 Task）

**Run（执行）**:
某次 Task 被触发后的单次运行记录（取数 → 渲染 → 投递的结果与日志）。
_Avoid_: execution, 实例

**Designer（PDF 设计器）**:
浏览器里拖拽编辑模板的 Web 界面（画布、组件库、属性面板、预览/导出）。
_Avoid_: editor（太泛）, IDE

**Task Designer（任务设计器）**:
独立 Web 页面，配置与编排 Task；通过 templateId 关联模板，不负责画版式，也不配组件 binding。
_Avoid_: 调度台, job 编辑器