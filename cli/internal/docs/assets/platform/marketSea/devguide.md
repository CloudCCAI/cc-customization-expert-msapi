# CloudCC 公海池设置 CLI 完整指南

## 1. 范围与版本

本指南适用于技能 `2.3.22+`、MetadataService `1.2.28+`。CLI 规范资源名是 `marketSea`，兼容
`marketsea`、`market-sea`、`market-seas`、`pool`；服务端 Domain 是 `market-seas`。只支持
`Account/account/001` 与 `Lead/lead/004`。

MSAPI 在租户关系库中把池根、成员、字段、生成队列、队列对象和队列成员作为一个事务聚合；开关由
MetadataService 审计后通过 `binding` 头调用 setup-service。Lightning UIAPI 复用标准
`accountMarketSeaSetup`、`accountMarketSeaMemSetup`、`marketseaSwitch` 接口。Horizontal UIAPI 失败关闭。

## 2. Provider 能力

| Provider | 读取/写入 | 安全语义 |
|---|---|---|
| MSAPI | 完整 | plan-first、事务、漂移检查、语义回读、changes、rollback；开关调度任务仅可补偿 |
| Lightning UIAPI | 完整标准接口 | patch 前读取完整状态，用户上限按自然键防重，写后回读；`ledger=false`、`rollback=false` |
| Horizontal UIAPI | 不支持 | 认证/网络前失败关闭，使用 MSAPI |

## 3. 读取、候选与诊断

```bash
cloudcc capabilities marketSea <projectPath> <Account|Lead>
cloudcc get marketSea <projectPath> <Account|Lead> [filter]
cloudcc detail marketSea <projectPath> <Account|Lead> <id-or-unique-name>
cloudcc candidates marketSea <projectPath> <Account|Lead> <users|fields> [filter] [--include-inactive]
cloudcc limits marketSea <projectPath> <Account|Lead>
cloudcc switch marketSea <projectPath> <Account|Lead>
cloudcc impact marketSea <projectPath> <Account|Lead> <pool-selector> delete
cloudcc audit marketSea <projectPath> <Account|Lead>
```

写入应优先使用候选 ID。名称只允许在目标对象内唯一解析；歧义失败。`audit` 检查根、成员角色、字段、生成
队列镜像和上限自然键。`impact` 阻断仍被业务记录引用的池；不要使用数据库手工删除绕过保护。

## 4. 创建与更新

`pool-create.json`：

```json
{
  "object":"Lead",
  "name":"华东潜客公海池",
  "allowSelfClaim":true,
  "autoRecycleEnabled":true,
  "recycleRules":{"noFollowAfterClaimDays":7,"noFollowAfterLastActivityDays":14,"noConversionAfterClaimDays":30,"recycleReminderDays":2,"recycleSelfCreated":false},
  "managersMayChangePool":true,
  "allowTransferFromOtherPools":true,
  "managers":["usr-manager"],
  "members":["usr-member"],
  "managerFields":["Name","Company","OwnerId"],
  "memberFields":["Name","Company"]
}
```

```bash
cloudcc create marketSea . @pool-create.json
cloudcc update marketSea . Lead 华东潜客公海池 @pool-patch.json
cloudcc assign marketSea . Lead 华东潜客公海池 @assignment.json
cloudcc delete marketSea . Lead 华东潜客公海池
```

update 中省略字段表示保留；显式成员/字段数组表示完整替换。至少一个管理员，两套字段各 1–15 项，同一用户
不能同时是管理员和普通成员。Lead 只接受 `noConversionAfterClaimDays`；Account 只接受
`noOpportunityAfterClaimDays`、`noWonOpportunityAfterClaimDays`。生成队列对象必须等于目标对象，成员必须等于
管理员与普通成员并集；任何镜像漂移都会阻断 MSAPI 写入。

## 5. 持有上限

```json
{"defaultLimit":200,"includeSelfCreated":true,"overrides":[{"user":"usr-a","limit":500}],"overridesMode":"merge"}
```

```bash
cloudcc configureLimits marketSea . Account @limits.json
cloudcc upsertLimit marketSea . Account usr-a 500
cloudcc deleteLimit marketSea . Account usr-a
```

`defaultLimit` 和用户 limit 必须为正整数。`configureLimits` 省略字段时保留原值；`overridesMode` 默认
`merge`，只有显式 `replace` 才完整替换。默认行按 `(objid, userid is null)`，用户行按 `(objid, userid)`
识别；发现重复自然键时所有写操作失败关闭，先人工治理，不能任选第一行。

## 6. 开关与认证

```bash
cloudcc setSwitch marketSea . Lead true
```

开关接口使用 `binding`，不是 `accessToken`。Lightning 项目可在活动环境配置 `binding`，或临时使用
`CLOUDCC_BINDING`。开启可能登记回收与提醒调度任务；回滚/关闭只能恢复开关值，不能保证撤销已登记任务，
因此变更记录会标注 `nonReversibleEffects=market-sea-job-registration`。

## 7. MSAPI 计划与回滚

```bash
cloudcc create marketSea . @pool-create.json
cloudcc apply msapi . <planId>
cloudcc changes msapi . <operationId>
cloudcc rollback-plan msapi . <operationId>
cloudcc rollback msapi . <operationId>
```

apply 前重新读取完整聚合并比较 before hash；变化时返回状态漂移错误，需要重新 detail/plan。关系库写入和回读
处于同一事务。开关属于远程补偿语义；网络结果不确定时先读取 switch，不要盲目重复开启。

## 8. 常见错误

| 错误 | 处理 |
|---|---|
| `market_sea_object_unsupported` | 只使用 Account 或 Lead |
| `market_sea_selector_ambiguous` | 使用池 ID |
| `market_sea_spec_invalid` | 检查 JSON 类型、成员/字段、回收天数关系 |
| `market_sea_queue_invalid` | 人工审计生成队列镜像，勿自动猜测修复 |
| `market_sea_limit_duplicate` | 清理重复默认/用户上限行后重试 |
| `market_sea_delete_reference` | 先迁移业务记录和已知元数据引用 |
| `market_sea_readback_mismatch` | 停止重试，读取当前状态和 changes |
| `market_sea_binding_required` | 配置有效 binding，不要改用 accessToken |
| `market_sea_horizontal_uiapi_unsupported` | 使用 MSAPI |

## 9. 最小权限与自动化建议

固定使用对象和资源 ID，保存 plan/operation ID，把 candidates、impact、plan、apply、readback 分为可观测步骤。
令牌仅授予所需设置权限；日志、fixture、技能包不得包含真实 binding、accessToken、用户邮箱或客户数据。
