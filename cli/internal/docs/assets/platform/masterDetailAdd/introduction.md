# 主从录入设置

`masterDetailAdd` 是对象级主从录入设置 Domain，用于管理主对象页面中可直接录入的从对象明细。它覆盖设置列表、详情、候选关系字段、创建、更新、删除、全量排序、计划回读与补偿回滚。

```bash
cloudcc capabilities masterDetailAdd . Order
cloudcc candidates masterDetailAdd . Order
cloudcc get masterDetailAdd . Order
cloudcc detail masterDetailAdd . Order bed-id
```

写操作只生成 MetadataService 计划，需审阅后显式执行 `cloudcc apply msapi <planId>`。直接 UIAPI 与横版通道当前均拒绝路由，避免绕过关系库、租户 Mongo 和配额副作用的一致性检查。

完整 spec、三态字段和回滚说明见 `cloudcc doc masterDetailAdd devguide`。
