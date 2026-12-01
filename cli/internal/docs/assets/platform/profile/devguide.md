# CloudCC 简档 CLI 开发说明

## 用户操作：缺失权限配置项的检查与补建

### 适用场景

当对象、应用、菜单、字段、记录类型或系统权限已经存在，但某个简档中看不到对应配置项时，先使用
`audit`。不要直接改数据库，也不要把“缺少配置行”理解成应该自动授予权限。

补建历史租户（包括关系表没有业务唯一索引的租户）要求 MetadataService 1.2.30 或更高版本。仅更新
CLI/技能不能替代服务端升级；可先通过 MetadataService `/ccmonitor/sck` 的 `codeVersion` 核对版本。

| resource-type | 配置位置 | 补建安全默认 |
| --- | --- | --- |
| `objects` | 对象权限 | 配置项存在，六项对象操作权限全部关闭 |
| `applications` | 应用可见性 | 关闭、非默认 |
| `menus` | 菜单/选项卡 | 隐藏、移动端关闭 |
| `fields` | 字段级安全 | 不可见、只读；加密字段额外关闭解密可见 |
| `record-types` | 记录类型 | 关闭、非默认；仅在布局可唯一解析时补布局关系 |
| `permissions` | 系统权限 | 关闭 |
| `layouts` | 页面布局 | 只支持检查；通过记录类型补建必要布局关系 |

### 1. 检查单个资源

简档参数可使用精确 ID、名称或 API 名称；CLI 会先解析成唯一简档 ID。

```bash
cloudcc audit profile <projectPath> <profile> <resource-type> <resource-id>
cloudcc audit profile . Sales objects a0B000000000001
cloudcc audit profile . sales fields a0F000000000001
```

### 2. 批量只读检查

一次只能检查同一个简档、同一种资源类型，可提供 1–100 个不同的精确资源 ID：

```bash
cloudcc audit profile . Sales objects a0B000000000001,a0B000000000002
```

CLI 返回每项结果和状态计数。重复 ID、空 ID 或超过 100 个 ID 会在本地拒绝。

### 3. 理解检查状态

| status | 含义 | 建议 |
| --- | --- | --- |
| `PRESENT` | 唯一关系存在 | 不需要补建 |
| `MISSING_REQUIRED` | 平台规则要求存在但缺失 | 核对资源后生成补建计划 |
| `OPTIONAL_UNASSIGNED` | 当前没有显式分配 | 只有确实需要配置入口时才补建 |
| `UNKNOWN` | 无法证明历史授权意图，或租户结构不可读 | 先核对 `reason`，不得批量盲修 |
| `DUPLICATE` | 存在重复关系 | 不使用补建；先处理数据冲突 |
| `ORPHAN` | 关系指向缺失、删除或错误归属的资源 | 不使用补建；先处理孤儿数据 |
| `RESOURCE_UNAVAILABLE` | 资源不存在、已删除或 ID 不精确 | 修正资源 ID，不补建 |

对象、应用、系统权限缺行常返回 `UNKNOWN/no_relation_creation_intent_unverified`。这表示系统能确认配置
行缺失，但不能推断历史上应该授予什么权限。

### 4. 生成补建计划

`repair` 每次只接受一个资源 ID，并且只生成计划：

```bash
cloudcc repair profile <projectPath> <profile> <resource-type> <resource-id>
cloudcc repair profile . Sales objects a0B000000000001
```

检查返回的 `planId`、`steps`、`targetTable`、`mutation.values` 和警告。已有唯一正确关系时，计划应为
零写入；不要为了得到写入步骤而删除已有关系。

### 5. 执行与复查

确认计划只包含预期缺失关系后执行：

```bash
cloudcc apply msapi <projectPath> <planId>
cloudcc operation msapi <projectPath> <operationId>
cloudcc changes msapi <projectPath> <operationId>
cloudcc audit profile <projectPath> <profile> <resource-type> <resource-id>
```

计划生成后，如果资源、简档范围或目标关系被其他请求修改，执行会拒绝。重新检查并生成新计划，不要
绕过冲突保护。成功后检查状态应为 `PRESENT`。

### 6. 回滚

只有本次操作真实插入的关系可以回滚：

```bash
cloudcc rollback-plan msapi <projectPath> <operationId>
cloudcc rollback msapi <projectPath> <operationId>
```

如果补建记录后来被修改、被其他配置引用，或关系范围发生变化，回滚会拒绝，避免删除有效配置。

### 7. 操作边界

- 不提供整租户一键修复。
- 批量 `audit` 只读，结果必须逐条确认后生成补建计划。
- `layouts` 不能直接补建，因为布局分配不是单纯权限开关。
- 补建只插入缺失行，不覆盖任何现有权限。
- 无业务唯一索引不会阻断补建；执行仍会锁定简档和资源、事务内复查、写后要求唯一精确回读。
- 补建期间避免在 Setup 与 CLI 中同时编辑同一简档和资源；不要通过 SQL、setup-service 私有接口或
  重复提交绕开计划和回滚保护。

### 8. 新建资源的自动配置项

CLI 创建对象、应用、菜单、字段、记录类型和系统权限时，默认在 spec 中补充：

```json
{"completeProfileRelations": true}
```

这只补齐缺失配置行，保留请求中明确提交的简档权限。直接调用 MetadataService 的既有客户端仍保持
兼容，只有显式传入该参数才启用完整覆盖。确实需要复现旧行为时可以显式传 `false`；不建议把它作为
长期默认，因为新资源可能再次出现简档配置项缺失。

## 读取契约

简档读取使用 MetadataService 专用端点：

```text
GET /metadata/v1/profiles?filter=<text>
GET /metadata/v1/profiles?selector=<id-or-name-or-apiName>
GET /metadata/v1/profiles/{id}
GET /metadata/v1/profiles/{id}/capabilities
GET /metadata/v1/profiles/{id}/settings?section=<section>&object=<selector>
GET /metadata/v1/profiles/{id}/candidates?section=<section>&object=<selector>
```

- `filter` 对 ID、名称、API 名称和描述做不区分大小写的包含匹配。
- `selector` 对 ID、名称和 API 名称做精确匹配，并返回全部精确匹配项。
- CLI 的 detail/delete 必须检查结果数量为 1；数量为 0 或大于 1 时 fail closed。
- `/metadata/v1/profiles/{id}` 只接受已经解析出的 ID，返回简档详情、用户引用计数、权限关联行计数和 `relations` 明细。

`detail profile` 的 `relations` 会展开：

- `tp_sys_profile_infoset`：应用、选项卡、对象、记录类型等可见性与默认标记。
- `tp_sys_profile_field`：对象字段可见/只读设置。
- `tp_sys_profile_layout`：简档、对象、记录类型到页面布局的映射。

验收记录类型可见性时，不要只看关联行数量；必须确认目标 profile 的 `recordtype` 行 `isenable=true`、`isdefault=true`，且 `tp_sys_profile_layout` 中存在对应 `recordtypeId + layoutId`。

## CLI 用法

```bash
cloudcc get profile <projectPath> [filter]
cloudcc detail profile <projectPath> <id|name|apiName>
cloudcc capabilities profile <projectPath> <id|name|apiName>
cloudcc settings profile <projectPath> <id|name|apiName> <section> [object]
cloudcc candidates profile <projectPath> <id|name|apiName> <section> [object]
cloudcc audit profile <projectPath> <id|name|apiName> <resource-type> <resource-id[,resource-id...]>
cloudcc repair profile <projectPath> <id|name|apiName> <resource-type> <resource-id>
cloudcc create profile <projectPath> <specJson|@file>
cloudcc update profile <projectPath> <specJson|@file>
cloudcc delete profile <projectPath> <id|name|apiName>
cloudcc apply msapi <projectPath> <planId>
```

## 创建契约

`profiles.create` 默认与 setup-web `/api/profile/newProfile` 和 setup-svc `ProfileService.copyProfile` 对齐，必须提供 `copyFromId`（兼容别名 `copyFromProfileId`）。创建计划会：

1. 新建 `tp_sys_profile` 和当前语言 `tp_sys_multi_lang`。
2. 复制来源简档除 `afe0000102`、`afe01002` 外的全部 `tp_sys_profile_infoset`。
3. 复制来源简档全部 `tp_sys_profile_field` 和 `tp_sys_profile_layout`。

这表示复制来源子图及其状态，不表示扫描权限定义表并生成租户所有权限。

```json
{
  "newProfileName": "销售经理简档",
  "copyFromId": "aaa000003",
  "type": "cloudcc"
}
```

显式空白创建使用 `blank: true`。它与 `copyFromId` 互斥，且不会产生任何默认权限关系：

```json
{
  "newProfileName": "空白集成简档",
  "blank": true,
  "type": "cloudcc"
}
```

没有 `copyFromId` 且没有 `blank: true`，或同时提供两者，计划阶段即失败。

## 更新契约

### Contract 2 扩展操作（MetadataService 1.2.0+）

扩展操作为 `replace-applications`、`replace-tabs`、`replace-system-permissions`、`replace-object-permissions`、`replace-mobile-settings`、`replace-integrations`、`replace-field-security`、`replace-record-types`、`replace-login-times`、`create-login-ip`、`update-login-ip`、`delete-login-ip`、`replace-encrypted-field-visibility` 和 `update-password-policy`。调用格式：

```bash
cloudcc replace-field-security profile . @profile-field-security.json
cloudcc replace-login-times profile . @profile-login-times.json
cloudcc update-password-policy profile . @profile-password-policy.json
```

CLI 2.3.0 先检查服务端 `profiles.contractVersions`。扩展操作只在包含 `2` 时发送，并自动写入 `profileContractVersion: 2`；否则在创建 plan 前失败。CLI 2.2.125 不发送该字段，因此连接 MetadataService 1.2.0 时仍保持 Contract 1。默认列表、详情 JSON 和旧 create/update/delete 语义不变。

Contract 2 创建通过 `/api/profile/newProfile` 执行配额和平台副作用；密码策略通过 `/api/passwordpolicy/query|save` 完整替换并回读。两者提交超时均为 `APPLY_UNCERTAIN`，禁止盲重试。密码策略回滚分类为 `COMPENSATING_PARTIAL`，不能精确逆转用户 `latest_psw_date` 初始化与缓存时序。

`profiles.update` 是 existing-row-only 操作：每个 `infosetUpdates`、`objectPermissions`、`tabPermissions`、`systemPermissions` 或 `loginRestrictions` 元素必须携带已有 `id`/`profileInfosetId`。服务端校验该行确实属于目标 profile，然后只生成 `UPDATE`。

允许修改的状态列为：

- `isenable` / `enabled`
- `appState`
- `tabState`
- `objOperateType` / `objectOperateType` / `operateType` / `crud`
- `assignDispatch`
- `ismobiletab` / `mobileTab`

关系身份和内容字段不可通过 update 修改：`profileId`、`category/infoCategory`、`relateId/relatedId`、信息集 `description` 均被拒绝。缺失行不会 upsert。

旧 setup-web 保存载荷中的 `appEnable`、`appState`、`tab`、`tabMoblieInfo`、`permission`、`objPermission`、`appMainpageid`、`aboutmeid`、`aboutmeremark`、`mobilecolleagueshowmanage`、`mailchimp`、`assignDispatch` 在 update 中会明确报错，不能再被静默忽略。先读取 detail 中的关系 ID，再提交结构化 existing-row update。

字段权限、布局分配、记录类型权限和权限定义不是本 update 的新增入口；使用相应领域命令维护。

历史 URI 编码 JSON 查询仍可作为单参数传入；CLI 会从 `selector`、`id`、`profileId`、`apiName`、`profilename`、`profileName`、`name` 或 `filter` 中提取明确值。新脚本建议直接传普通文本参数。

## 删除保护

MetadataService 对 profiles delete 执行两阶段保护：

1. 创建 plan 前验证目标 ID 存在、不是 `aaa000001`，且没有 `tp_sys_user.profile_id` 引用。
2. apply 的数据库事务内锁定目标简档行和对应用户引用范围，再次验证；失败时 operation 标记为 `FAILED`，不执行任何删除 mutation。

删除计划按以下顺序清理：

1. `tp_sys_profile_infoset`
2. `tp_sys_profile_field`
3. `tp_sys_profile_layout`
4. `tp_sys_multi_lang`
5. `tp_sys_profile`

不要绕开 CLI/MetadataService 直接拼接 SQL，也不要在重名情况下自动选择第一条记录。

## 验证建议

```bash
# 只读验证
cloudcc get profile .
cloudcc detail profile . <unique-id>

# 计划验证；不要立即 apply
cloudcc delete profile . <disposable-profile-id>

# 在明确授权的可丢弃窗口执行后审计
cloudcc apply msapi . <planId>
cloudcc changes msapi . <operationId>
cloudcc rollback-plan msapi . <operationId>
```

真实租户写入必须使用可丢弃简档，并先确认没有用户引用。系统管理员简档只应验证“被拒绝”，不得尝试绕过保护。
