# 主从录入设置开发指南

本指南适用于技能 `2.3.37+`、MetadataService `1.2.38+`。CLI 资源名为 `masterDetailAdd`，兼容 `master-detail-add`、`master-detail-adds`；服务端 Domain 为 `master-detail-adds`。

## 查询与发现

```bash
cloudcc capabilities masterDetailAdd <projectPath> <object>
cloudcc candidates masterDetailAdd <projectPath> <object>
cloudcc get masterDetailAdd <projectPath> <object>
cloudcc detail masterDetailAdd <projectPath> <object> <id-or-related-field>
```

`object`、`relatedField`、记录类型均可使用稳定 ID 或 API 名。系统保护字段或已占用字段不会被当作可创建候选。

## 创建与修改

```json
{"object":"Order","name":"订单明细","relatedField":"order_items","enabled":true,"required":true,"defaultRows":2,"style":"statistics","recordTypeMappings":[{"masterRecordType":"standard_order","childRecordTypes":["standard_item"]}]}
```

```bash
cloudcc create masterDetailAdd . @create.json
cloudcc update masterDetailAdd . Order bed-id @patch.json
cloudcc delete masterDetailAdd . Order bed-id
cloudcc reorder masterDetailAdd . Order @order.json
```

`style` 仅接受 `compact` 或 `statistics`；`defaultRows` 必须是正整数。更新采用三态语义：字段省略表示保留，显式空数组表示清空记录类型映射。`reorder` 必须提交该对象当前全部设置的 ID，防止静默丢项。

## 执行与回滚

写命令只返回 plan。审阅后执行 `cloudcc apply msapi <planId>`，再用 `cloudcc changes msapi <changeSetId>` 回读，必要时执行 `cloudcc rollback msapi <changeSetId>`。

权威写入委托 setup-service，因为一次操作同时涉及关系库、`Tp_Sys_MaterDetailAddSetup` 租户 Mongo、记录类型映射和 `RES026` 配额。删除后的恢复属于 `COMPENSATING_PARTIAL`：配置可恢复，但内部 `bed` ID 可能重建。

## Provider 限制

- MSAPI：完整支持计划、应用、回读、变更集与补偿回滚。
- Lightning UIAPI：当前不可用，后续独立适配，不允许透明降级为未经审计的直写。
- Horizontal UIAPI：没有已验证的维护中契约，始终 fail closed。
