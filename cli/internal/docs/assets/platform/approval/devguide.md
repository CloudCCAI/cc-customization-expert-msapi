# CloudCC 批准过程 CLI 命令说明

## 命令总览

批准过程属于 MetadataService domain，domain 名为 `approval-processes`，常用别名为 `approval`。

```bash
cloudcc normalize approval @approval-process.json
cloudcc validate approval @approval-process.json
cloudcc plan approval @approval-process.json
cloudcc apply msapi <planId>
cloudcc operation msapi <operationId>
cloudcc changes msapi <operationId>
cloudcc rollback-plan msapi <operationId>
cloudcc rollback msapi <operationId>
cloudcc mutate msapi approval update @approval-process-patch.json
```

完整 domain 写法同样可用：

```bash
cloudcc plan msapi approval-processes @approval-process.json
```

## 最小示例

```json
{
  "id": "demo_appr_contract",
  "apiName": "demo_contract_approval",
  "name": "合同审批",
  "targetObject": "contract",
  "active": false,
  "enabled": true,
  "conditions": [
    {
      "id": "demo_apc_amount",
      "fieldId": "discount_amount",
      "operator": "greaterThan",
      "value": "5000"
    }
  ],
  "steps": [
    {
      "id": "demo_apst_manager",
      "name": "经理审批",
      "apiName": "manager_review",
      "index": 1,
      "approverType": "role",
      "approvers": [
        {
          "type": "role",
          "id": "manager"
        }
      ],
      "layoutFields": [
        {
          "id": "demo_apsf_amount",
          "fieldId": "discount_amount",
          "required": true
        }
      ]
    }
  ]
}
```

## 智能体工作流

1. 使用 `normalize` 检查 domain 和基本结构是否能被服务识别。
2. 使用 `validate` 获取缺失字段和警告。
3. 使用 `plan` 生成计划；报告中记录 `planId`、`operationId`、`riskLevel` 和步骤数量。
4. 需要写入时再执行 `apply`。
5. 写入后用 `changes` 查看每个表的 before/after/rollback 快照。
6. 回退前先用 `rollback-plan` 预览，再用 `rollback` 执行。

## 条件集合精确替换

MetadataService 1.2.31+ 使用显式 `conditionWriteMode=replace`。替换前必须读取 `detail approval`，保留要修改
条件的既有 `id`，并提交每个目标作用域的完整条件数组：

```json
{
  "id": "demo_appr_contract",
  "conditionWriteMode": "replace",
  "conditions": [
    {
      "id": "demo_apc_amount",
      "fieldId": "discount_amount",
      "operator": "greaterThan",
      "value": "10000",
      "seq": 1
    }
  ],
  "steps": [
    {
      "id": "demo_apst_manager",
      "conditions": []
    }
  ]
}
```

- 顶层 `conditions` 只替换入口条件；`steps[].conditions` 只替换对应步骤条件。
- 缺少该属性表示保持原集合；显式空数组表示清空该作用域。
- 显式条件 ID 必须仍属于同一作用域。无 ID 时仅复用唯一的完整语义匹配；歧义会在 plan 阶段失败。
- 计划保存旧聚合快照；步骤、条件、布局或审批实例在 plan 后变化时 apply 返回 409，必须重新计划。
- 写后回读不等于目标条件集合时整个事务回滚。

## 安全删除

删除审批流程前先读取详情并生成计划。MetadataService 会：

1. 拒绝存在 `tp_sys_approval_instance` 引用的流程；
2. 在 apply 事务中重新检查审批根、步骤、条件、布局和实例范围；
3. 依次删除步骤条件、步骤布局、入口条件、步骤和审批主记录；
4. 验证上述自有结构全部消失；
5. 保留平台动作关系，不删除运行实例、请求、历史数据或相关列表。

历史孤儿条件不会自动清理，必须另行只读审计并生成独立修复计划。

## 约束

- 新建或测试批准过程建议 `active=false`，待公式、审批人和通知动作全部确认后再启用。
- 运行时审批实例、审批请求和历史记录不是元数据配置，MetadataService 不会写入这些表。
- 条件集合替换和安全删除要求 MetadataService 1.2.31+；旧服务只能使用原兼容语义。
- 条件和动作字段目前按 CloudCC 元数据表通用结构保存，复杂公式和动作执行体仍需结合项目规范复核。
