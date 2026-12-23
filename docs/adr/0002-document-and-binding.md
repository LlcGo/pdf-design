# 模板 JSON + 组件级字段绑定

模板以 JSON 为唯一真源（页 → 组件 → frame/props/binding）。运行时用独立的 Data Payload 注入；组件通过点分路径绑定，而不是在模板里写死业务数。这样同一版式可换数据，也适合定时任务每次换 Payload。

**Considered Options**: 导出前整表替换占位符（简单但图表/列表难表达）；设计器直连数据库（耦合重）。选路径绑定。

**Status**: accepted
