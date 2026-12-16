# CloudCC 触发器开发规范

## 1. 核心原则

触发器只做事件入口，复杂业务逻辑统一写入自定义类。

推荐职责划分：

- 触发器：获取参数、判断条件、调用自定义类、必要时报错
- 自定义类：承载业务规则、聚合其他类、负责编排逻辑

## 2. 开发规范

本文档中的 `CCService`、`DevLogger` 和 `UserInfo` 使用平台提供的类型名，示例不依赖具体包路径。

触发器编码前必须先查询其专用能力视图：

```bash
cloudcc capabilities highcode <projectPath> --resource triggers
cloudcc capabilities highcode <projectPath> excel --resource triggers
```

结果来自经过 SHA-256 完整性校验的真实 `cceg.jar` 编译包，会分别列出普通触发器和批量触发器的自动导入、注入变量、继承类型、可见库及方法。触发器 SOURCE 是平台包装的方法体片段，不能自行写 `import` 或声明命名类型；这与自定义类可提交完整顶级类、可显式导入类型的规则不同。该目录不是目标租户实时扫描，发布前仍以 setup-svc 远程 validate 为准。Fastjson 不属于可用二开能力，当前动态编译链路不支持。

- 一个对象的一个触发时机，只创建一个触发器
- 创建本地触发器骨架主用：`cloudcc create trigger <objectApi/TriggerName> [projectPath]`，例如 `cloudcc create trigger Account/AccountBeforeUpdate .`，生成 `backend/triggers/Account/AccountBeforeUpdate/`，并将 `Account` 写入 `config.json.schemetableName`。扁平 `<TriggerName>` 仅作为兼容入口。目录只用于本地组织，不能作为对象绑定事实源。
- 直接保存线上元数据使用：`cloudcc create trigger <projectPath> <triggerJson|@file>`。
- 尽量不要在触发器中直接开发业务逻辑
- 需要复用、编排、扩展的逻辑，统一下沉到自定义类
- 触发器或其调用的自定义类做查重、存在性判断、幂等判断时，必须把业务键写入查询条件；禁止先用 `1=1` 查询全表再循环比对。`cquery*` 相关方法有平台返回条数上限，默认通常为 5000 且可配置，所以这种写法除了性能差，还会在重复记录不在返回窗口内时漏判
- 触发器编码前必须先判断是否能用平台标准元数据能力解决，不局限于某个低代码功能：对象/字段、页面布局、验证规则、查重过滤器、工作流/审批、共享/权限、公式/汇总、自动编号、查找筛选、相关列表等能满足时，优先使用平台元数据；只有这些能力无法覆盖时，才把逻辑下沉到触发器或其调用的自定义类
- 触发器或其调用的自定义类不得在 `for`/`while` 循环内调用 `cquery*`、`cqlQuery*`、`pagedQuery` 等查询方法逐条补字段、逐条查重或逐条判断存在性；必须先收集记录 ID/业务键，批量查询并构建 Map 后再循环组装，避免 N+1 查询
- 触发器或其调用的自定义类使用 `cqlQuery` 时，默认必须为每个业务对象或别名拼接逻辑删除过滤，常见写法是 `is_deleted = '0'`、`a.is_deleted = '0'`；若目标对象实际字段为 `is_delete` 或其他名称，必须按实际字段拼接。只有明确处理回收站、删除审计或删除状态对比时才允许包含已删除数据
- 触发器调用的自定义类不要把 `net.sf.json.JSONObject`/`JSONArray` 作为业务返回结构；优先返回 `Map<String,Object>`、`List<Map<String,Object>>` 或明确 DTO，避免 `JSONNull` 运行时问题和低效 JSON 转换
- 触发器需要调用外部 HTTP 服务时，必须通过自定义类封装接口注册器 `CCRemoteClient` 调用，源码只使用已调试且为 `ACTIVE` 的 `apiCode`；不得在触发器中硬编码 URL。POST JSON 根数组（如 `["xxx"]`）由封装类使用只含 `"__rawBody"` 的参数 Map 发送，触发器只准备数据并调用该类。同步远程调用会延长保存事务，非强一致场景优先使用 commit 后触发、定时类或异步集成链路，并禁止无界重试。完整规则见 `platform/apiRegistrar devguide`

## 3. 触发时间

- `beforeInsert`：当新建、复制记录行满足触发器条件，执行触发器操作
- `beforeUpdate`：编辑记录行满足触发器条件，执行触发器操作
- `beforeUpsert`：新建和编辑、复制记录行满足触发器条件，执行触发器操作
- `beforeDelete`：删除记录行满足触发器条件，执行触发器操作
- `afterInsert`：新建、复制记录行满足触发器条件，执行触发器操作
- `afterUpdate`：修改记录行满足触发器条件，执行触发器操作
- `afterUpsert`：新建或编辑、复制记录行满足触发器条件，执行触发器操作
- `afterDelete`：删除记录行满足触发器条件，执行触发器操作
- `afterInsertCommit`：插入提交后，报错不会回滚
- `afterUpdateCommit`：更新提交后，报错不会回滚
- `afterUpsertCommit`：保存提交后，报错不会回滚
- `afterDeleteCommit`：删除提交后，报错不会回滚
- `approval`：审批

## 4. 可直接引用的参数

最新 cceg 普通触发器包装类继承 `CCService` 并实现 `TriggerFunction2`。SOURCE 区域不存在 `context` 变量，
可以直接引用下列上下文：

| 名称 | 类型 | 含义与边界 |
| --- | --- | --- |
| `userInfo` | `UserInfo` | 本次操作传给触发器的执行身份。审批场景由 main-svc 审批入口的 `UserInfo` 原样传入 |
| `record_old` | `Map<String,Object>` | 普通数据触发器的旧值 Map；标准审批动作与 `record_new` 收到同一个业务记录 Map，审批通知模板触发路径会传 `null`，不能当作审批前快照 |
| `record_new` | `Map<String,Object>` | 当前业务记录字段；审批触发器还可能包含下表的审批专用键 |
| `cclogger` | `DevLogger` | 当前用户上下文日志器；记录关键 ID 和分支，不记录凭据、完整审批意见或其他敏感正文 |
| 继承方法 | `CCService` 方法 | 可直接调用 `cquery*`、`cqlQuery*`、`pagedQuery` 等；完整签名见 `cloudcc doc classes devguide` |

接口注册器不是额外注入变量。需要调用外部 HTTP 时，应把调用封装在自定义类中，使用已经调试成功且
状态为 `ACTIVE` 的接口注册器 `apiCode` 创建/调用 `CCRemoteClient`；不得硬编码 URL，也不得把 `apiName`
当成 `apiCode`。完整契约见 `cloudcc doc apiRegistrar devguide`。

取记录值时，直接使用字段 API 名：

```java
record_old.get("name");
record_new.get("name");
```

### 4.1 `approval` 触发类型的准确含义

这里的 `approval` 是创建高代码触发器时选择的触发类型（`config.json.triggerTime=approval`）。它不是一个
名为 `Approval` 的普通对象触发器，也不新增 `context`。审批设计器把这个高代码触发器作为
`triggeraction` 挂到审批过程或步骤操作上，main-svc 执行该操作时调用触发器。

main-svc 标准审批动作当前调用为：

```java
approvalTrigger(userInfo, objectId, datalist.get(0), datalist.get(0), triggerIds);
```

因此在标准审批动作路径中，审批触发器的 `record_old` 和 `record_new` 是同一个 Map 实例。两者都包含
触发时重新读取的业务记录字段及随后写入的审批键。另一个审批通知模板触发路径明确传入
`oldRecord=null`、`newRecord=datalist.get(0)`；所以审批触发器必须把 `record_old` 当作可空值，而且任何路径都
不能把它当作可靠的审批前快照。需要真正的历史业务值时，必须依赖业务审计/历史数据。

### 4.2 `record_new` 中已由 main-svc 写入的审批键

键名区分大小写，尤其是 `approval_Id` 中的大写 `I`。以下值的运行时 Java 类型均按 main-svc 写入值处理；
当前实现主要是 `String`，但安全代码仍应先判空再 `toString()`，不要直接强制转换并假定非空。

| 键 | 主要类型 | 含义 | 空值/缺失边界 |
| --- | --- | --- | --- |
| `approval_Id` | `String` | 审批过程定义 ID，对应 `tp_sys_approval.id` | 过程或步骤能被正常解析时通常存在；异常/兼容分支不可假定 |
| `approval_instanceId` | `String` | 本次审批运行实例 ID，对应 `tp_sys_approval_instance.id` | 已创建实例的动作通常存在；必须判空 |
| `approval_stepId` | `String` | 当前或本次动作关联的审批步骤 ID | 初始提交可为首步骤或条件分支步骤；调回为空；过程级动作也可能为空 |
| `approval_workItemId` | `String` | 当前审批工作项/请求 ID，对应 `tp_sys_approval_request.id` | 手工步骤批准/拒绝通常存在；初始提交、调回、重新分配过程操作等分支会写空字符串 |
| `approval_comments` | `String` | 本次操作传入的审批意见/备注 | 用户未填写、自动流转或调用方未传时可能为 `null` 或空字符串；不等同于完整审批历史意见 |

main-svc 还会在审批通知准备的特定模板触发路径写入下列键，并以 `record_old=null` 调用触发器：

| 键 | 类型 | 含义 |
| --- | --- | --- |
| `approval_emailAddress` | `List<String>` | 本次通知计算出的收件邮箱 |
| `approval_workItemIds` | `List<String>` | 本次通知关联的工作项 ID 集合 |
| `approval_userIds` | `List<String>` | 本次通知关联的用户 ID 集合 |

这些键不是审批设计器各操作节点的通用必有参数；只有确认当前触发器用于该通知模板路径时才能使用，并且
仍要判空。普通审批节点需要待办或审批人信息时应查询运行数据。

### 4.3 `userInfo` 是谁

`userInfo` 是审批操作入口收到的执行身份，main-svc 将其原样传给审批触发器：

- 初始提交：通常是提交操作的当前用户；
- 普通手工批准/拒绝：通常是点击操作的当前登录用户，也就是常见场景中的审批操作人；
- 调回/重新分配：是发起调回或重新分配的当前用户；
- 自动批准、条件跳过、相邻审批人合并等：可能只是推进流程的请求/执行上下文用户，不代表存在一次人工点击。

不能把 `userInfo.getUserId()` 定义成所有场景的“审批历史实际处理人”。批准/拒绝路径允许内部请求用
`actualApprover` 覆盖写入历史记录的 `actorid`，但传给触发器的仍是原始 `userInfo`；代理、委托、自动流转
也可能使分配人、原审批人、执行用户和历史处理人不同。业务含义应按下列来源区分：

| 要回答的问题 | 应使用的数据 |
| --- | --- |
| 谁执行了当前请求 | `userInfo.getUserId()` |
| 当前工作项分配给谁 | `tp_sys_approval_request.actorid`，按 `approval_workItemId` 查询 |
| 历史最终记录谁处理了该动作 | `tp_sys_approval_instance_his.actorid` |
| 委托/重新分配前的原审批人 | `tp_sys_approval_instance_his.original_actorid` 及相关重新分配字段 |
| 完整审批意见与各步状态 | `tp_sys_approval_instance_his.comments/step_status`，按实例查询 |

### 4.4 可挂载审批节点与上下文差异

setup-web 当前提供下列 `triggeraction` 挂载位置；main-svc 使用表中的 `triggerType` 查找并执行动作关系。

| 设计器节点 | `triggerType` | `stepId` | `workItemId` | 状态读取与执行用户说明 |
| --- | --- | --- | --- | --- |
| 初始提交操作 | `approvalfirstsubmit` | 首步骤、条件分支步骤或空 | 通常为空 | 实例已创建；可能仍为 `pending`，也可能因条件直接进入最终批准/拒绝；`userInfo` 通常是提交人 |
| 步骤审批前操作 | `approvalstepprevious` | 当前/即将进入步骤 | 通常为空 | 不是一次审批结论；不要把执行用户当作该步骤实际审批人 |
| 步骤批准操作 | `approvalstepapproved` | 当前步骤 | 手工路径通常有值 | 当前步骤结果已写入；若这是末步，最终批准操作还会另行执行 |
| 步骤拒绝操作 | `approvalsteprejected` | 当前步骤 | 手工路径通常有值 | 当前步骤结果已写入；若配置最终拒绝，随后还会执行最终拒绝操作 |
| 最终批准操作 | `approvalapproved` | 可能沿用末步骤，也可能为空 | 可能有值，也可能为空 | 已检查的 main-svc 路径在调用前已把实例置为批准，可按实例查询最终状态；自动路径下 `userInfo` 不等于人工审批人 |
| 最终拒绝操作 | `approvalrejected` | 可能沿用拒绝步骤，也可能为空 | 可能有值，也可能为空 | 已检查路径在调用前已写拒绝状态；实际处理人仍以历史记录为准 |
| 调回操作 | `approvalrecalled` | 空字符串 | 空字符串 | 实例已更新为调回；`userInfo` 是调回操作人 |
| 重新分配操作 | `approvalreassign` | 当前步骤或空 | 当前过程操作常写空 | `userInfo` 是重新分配操作人；新的工作项分配人需查询 request |
| 加签操作 | `insertapproval` | 加签关联步骤或空 | 常写空 | 仅在租户/设计器提供该动作时出现 |
| 加签批准操作 | `insertapprovalapproved` | 关联步骤 | 依执行分支而定 | 仍需用历史表确认实际处理人 |
| 加签拒绝操作 | `insertapprovalreject` | 关联步骤 | 手工路径通常有值 | 仍需用历史表确认实际处理人 |

同一次用户操作可能先后触发多个节点，例如“末步骤批准操作”之后再触发“最终批准操作”。所以外部推送、
下游单据创建等副作用必须按 `approval_instanceId + 业务动作` 做幂等，不能只按业务记录 ID 去重。

### 4.5 未注入数据的参数化查询

完整的 `cquery*`、`cqlQuery*` 说明位于 `cloudcc doc classes devguide`。审批运行表不是普通业务对象，
不使用业务对象的 `is_deleted` 过滤约定。下面只给审批场景所需的参数化查询；禁止拼接上下文 ID。

查询实例与最终状态：

```java
Object instanceValue = record_new.get("approval_instanceId");
if (instanceValue != null && instanceValue.toString().trim().length() > 0) {
    Map<String, Object> params = new HashMap<String, Object>();
    params.put("instanceId", instanceValue.toString());
    List<Map> instances = cqlQuerySafe(
        "SELECT id, approval_id, target_object_id, status, createdate " +
        "FROM tp_sys_approval_instance WHERE id = #bind($instanceId)",
        params
    );
}
```

查询当前工作项的分配审批人：

```java
Object workItemValue = record_new.get("approval_workItemId");
if (workItemValue != null && workItemValue.toString().trim().length() > 0) {
    Map<String, Object> params = new HashMap<String, Object>();
    params.put("workItemId", workItemValue.toString());
    List<Map> requests = cqlQuerySafe(
        "SELECT id, process_instance_id, stepid, actorid, original_actorid, target_object_id " +
        "FROM tp_sys_approval_request WHERE id = #bind($workItemId)",
        params
    );
}
```

查询实例的审批历史、实际处理人和意见：

```java
Object instanceValue = record_new.get("approval_instanceId");
if (instanceValue != null && instanceValue.toString().trim().length() > 0) {
    Map<String, Object> params = new HashMap<String, Object>();
    params.put("instanceId", instanceValue.toString());
    List<Map> history = cqlQuerySafe(
        "SELECT id, process_instance_id, stepid, workitemid, step_status, actorid, " +
        "original_actorid, comments, createdate, lastmodifydate " +
        "FROM tp_sys_approval_instance_his " +
        "WHERE process_instance_id = #bind($instanceId) ORDER BY createdate ASC",
        params
    );
}
```

历史表的 `stepid` 在自动条件分支中可能带 `^` 后缀，不能始终直接等同于审批定义步骤 ID。需要关联
`tp_sys_approval_step` 时应先按目标环境现有数据验证其规范化规则。审批运行表和字段属于平台内部契约，
升级或私有部署存在差异时，必须先在目标环境做只读编译/查询验证，查询失败不得用空结果冒充“没有审批数据”。

### 4.6 最终批准操作的最小写法

下面的触发器应只挂在“最终批准操作”。示例读取实例 ID 并核对最终状态；实际副作用应下沉到自定义类，
并按实例 ID 做幂等。

```java
Object instanceValue = record_new.get("approval_instanceId");
if (instanceValue == null || instanceValue.toString().trim().length() == 0) {
    throw new IllegalStateException("final approval trigger missing approval_instanceId");
}

Map<String, Object> params = new HashMap<String, Object>();
params.put("instanceId", instanceValue.toString());
List<Map> rows = cqlQuerySafe(
    "SELECT id, status FROM tp_sys_approval_instance WHERE id = #bind($instanceId)",
    params
);
if (rows == null || rows.size() != 1) {
    throw new IllegalStateException("approval instance not found or ambiguous");
}
cclogger.devLogInfo("final approval instance=" + instanceValue + ", status=" + rows.get(0).get("status"));
// TODO: 调用自定义类执行幂等的最终批准业务逻辑。
```

## 5. 保存前提示

在记录保存前可使用：

```java
trigger.addErrorMessage("提示内容");
```

用于向用户提示并阻断保存。

## 8. 推荐写法

CLI 生成的触发器外层会提供当前 `userInfo` 和 `cclogger` 上下文；SOURCE 区域只编排自定义类，不要重新声明同名类型或包级辅助类。

触发器中只保留入口逻辑：

```java
public class MyTrigger extends CCTrigger {
    public MyTrigger() {
        super(userInfo);
        // @SOURCE_CONTENT_START
        cclogger.devLogInfo("MyTrigger start");
        try {
            MyTriggerService service = new MyTriggerService(userInfo,(CCService)this);
            service.execute(record_old, record_new);
        } catch (Exception e) {
            throw new RuntimeException(e);
        }
        // @SOURCE_CONTENT_END
    }
}
```

自定义类中承载业务实现：

```java
import java.util.Map;
// @SOURCE_CONTENT_START
public class MyTriggerService {
    private UserInfo userInfo;
    private CCService cs;

    public MyTriggerService(UserInfo userInfo) {
        this(userInfo, new CCService(userInfo));
    }

    public MyTriggerService(UserInfo userInfo, CCService cs) {
        this.userInfo = userInfo;
        this.cs = cs;
    }

    public void execute(Map<String, Object> record_old, Map<String, Object> record_new) {
        logger.devLogInfo("MyTriggerService.execute start");
        // 在这里编写业务逻辑
    }
}
// @SOURCE_CONTENT_END
```

## 9. 触发器元数据与 CLI 契约

触发器的真实元数据表是 `tp_sys_trigger`。它属于 CloudCC 原生高代码资源，不属于 MetadataService 低代码账本。资源名 `trigger` 与 `triggers` 完全等价；命令参数统一为“项目路径优先”。

不能根据 REST 命名习惯猜测 `/api/trigger/list`、`/api/trigger/detail` 或 `/api/trigger/delete`。真实 setup-svc 契约如下：

| 操作 | 真实端点 | 关键请求 |
| --- | --- | --- |
| 全局列表 | `POST /api/triggerSetup/getTriggerByCondition` | `shownum`、`showpage`、`sname`、`objId`、`fid`、`rptcond`、`rptorder` |
| 详情 | `POST /api/trigger/newobjtrigger` | `{ "id": "<triggerId>" }` |
| 发布前校验 | `POST /api/trigger/validate` | 当前触发器源码和元数据 |
| 创建/更新 | `POST /api/triggerSetup/saveTrigger` | `TpSysTriggerVO` 字段 |
| 删除 | `POST /api/triggerSetup/deleteTrigger` | `{ "id": "<triggerId>" }` |

`POST /api/trigger/queryTriggerList` 是按 `objid` 查询的对象级接口，不是全局列表。没有 `objid` 时即使返回成功和空列表，也不能据此判断租户没有触发器。

### 9.1 查询全局列表

```bash
cloudcc get trigger <projectPath> [nameOrQueryJson]
cloudcc get triggers <projectPath> [nameOrQueryJson]
```

不传查询条件时，CLI 使用：

```json
{
  "shownum": "2000",
  "showpage": "1",
  "sname": "",
  "objId": "",
  "fid": "",
  "rptcond": "lastmodifydate",
  "rptorder": "desc"
}
```

第二个参数可以是名称字符串，也可以是 JSON/`@file` 覆盖上述查询字段。

### 9.2 查询详情与删除

```bash
cloudcc detail trigger <projectPath> <id|name|apiName>
cloudcc delete trigger <projectPath> <id|name|apiName>
```

CLI 会先从全局列表按 `id`、`name`、`apiname` 或 `apiName` 精确解析唯一 ID，再调用详情或删除端点。名称/API 名匹配到多条时必须失败并要求使用唯一 ID，禁止猜测后执行删除。

`pull` 和 `pullList` 当前与 `detail` 使用同一只读详情契约并输出服务端响应，不宣称已经写入本地目录。

### 9.3 创建、更新与发布

直接保存元数据。传两个参数时第一个是项目路径；只传 JSON/`@file` 时使用当前目录作为项目路径，便于在项目根执行：

```bash
cloudcc create trigger <projectPath> <triggerJson|@file>
cloudcc create triggers <triggerJson|@file>
cloudcc update trigger <projectPath> <triggerJson|@file>
cloudcc save trigger <projectPath> <triggerJson|@file>
```

`update` 必须包含 `id`。常用字段包括 `id`、`name`、`apiname`、`apiName`、`isactive`、`folderid`、`version`、`triggerTime`、`targetObjectId`、`remark` 和 `triggerSource`。可以用 `sourceFile` 指向带 SOURCE 标记的本地 Java 文件；CLI 会读取标记内内容。创建时可以省略 `triggerSource`，CLI 会补一行无业务逻辑的注释，避免 setup-svc 因空源码失败；需要实际业务逻辑时仍应显式传 `triggerSource` 或 `sourceFile`。

创建本地骨架与发布：

```bash
cloudcc create trigger <objectApi/TriggerName|TriggerName> [projectPath]
cloudcc publish trigger <objectApi/TriggerName|TriggerName> [projectPath]
```

`publish trigger` 的发布顺序固定为：

1. 更新已有触发器时先读 `POST /api/trigger/newobjtrigger`，取得线上 `version`；线上 version 为空时按旧版 `2` 处理；新建时使用 setup-svc 新版触发器版本 `3`。
2. 远程 validate，调用 `POST /api/trigger/validate`。
3. 保存，调用 `POST /api/triggerSetup/saveTrigger`。
4. 保存后再次读取 detail，并把线上 ID、API 名和版本写回本地 `config.json`。

发布前会从本地 `config.json` 读取 `targetObjectId` 和 `triggerTime`。`targetObjectId` 才是触发器所属对象的权威标识，`triggerTime` 是触发时机；`schemetableName` 是对象 API 辅助信息。推荐的 `objectApi/TriggerName` 创建方式会从目录参数填写 `schemetableName`，但不会把 API Name 冒充对象 ID；创建后仍需填写真实 `targetObjectId` 和 `triggerTime`，否则 publish 会在任何网络请求前明确阻断。扁平 `<TriggerName>` 只创建未记录对象 API 的兼容骨架。


远程 validate 失败时，CLI 必须返回 setup-svc 的 `returnInfo`、`data.errors`、`data.warnings` 和原始 `responseBody`，并且不能继续 save。

从 CLI/技能 `2.2.7` 开始，`publish trigger` 要求 CLI 发布能力和目标 setup-svc validate 能力，目标 setup-svc 建议至少为 `19.3.R20`，因为旧版本 setup-svc 不提供 `/api/trigger/validate`。高代码发布本身不要求 MetadataService 版本；setup-svc 分支版本只做初始化/doctor 提醒，不按字符串直接阻断。

`/api/trigger/validate` 的实际入参类型是 `TriggerVo`。服务端实际读取：

| 字段 | validate 中的作用 | 是否必须 |
| --- | --- | --- |
| `triggerSource` | 待编译触发器源码 | 必须，不能为空 |
| `apiname` | 编译时使用的触发器 API 名；为空时服务端默认 `TriggerFunctionImpl` | 建议传，避免类名/诊断上下文退化为默认值 |
| `triggerTime` | 判断是否 batch trigger：`beforeBatch`、`afterBatch`、`commitBatch` 会按 batch 模板编译 | batch 触发器必须传；普通触发器建议传 |
| `version` | 传给编译器和 save 的触发器版本 | CLI 创建默认 `3`；更新优先使用线上 detail 返回的版本，线上为空按 `2` |

CLI 还会随 validate body 带上 `id`、`name`、`isactive`、`targetObjectId`、`remark`、`folderid`、`apiName` 等字段，这是为了和后续 `/api/triggerSetup/saveTrigger` payload 保持一致；这些字段不参与 validate 编译判断。

trigger 的 validate 和 save 编码规则不同：`/api/trigger/validate` 不做 URLDecoder 解码，所以 CLI 直接传原始 `triggerSource`；`/api/triggerSetup/saveTrigger` 会用 Java `URLDecoder` 解码 `triggerSource`，CLI 必须使用 query-component 兼容编码，确保源码里的字面量 `+` 编码为 `%2B`，不能使用会保留 `+` 的 path escaping。

业务响应出现 `result=false` 或失败 `returnCode` 时，CLI 必须返回错误并保留原始响应体，不能把 HTTP 200 当作保存成功。

### 9.4 文档命令

```bash
cloudcc doc platform/triggers introduction
cloudcc doc platform/triggers devguide
```

## 10. 当前项目中触发器的真实约束

这是 AI 最容易忽视、但必须先接受的现实约束。

### 10.1 触发器不是普通 Java 类容器

根据当前项目的实际文件结构，触发器目录可能是：

- 主用和历史抽取/迁移布局均为 `backend/triggers/<对象 API 名>/<触发器名>/`
- 扁平兼容布局为 `backend/triggers/<触发器名>/`

两种目录的主类都形如：

- 一级目录使用 `package triggers.<触发器名>;`
- 对象分组目录使用 `package triggers.<对象小写>.<触发器名>;`
- `public class Xxx extends CCTrigger`
- SOURCE 区域位于构造函数中

目录层级不是对象归属协议。发布时始终以 `config.json.targetObjectId` 为准，禁止从文件夹名称猜测或合成对象 ID。

这意味着：

- 触发器天然是“薄入口”
- 不适合承载超长业务逻辑
- 更不适合在触发器里构建一整套复杂服务
- 触发器源码和它调用的自定义类都必须遵守单个 Java 文件低于 2000 行的限制；复杂逻辑应拆成多个自定义类

## 11. AI 必须遵守的硬规则

### 11.1 只能通过 cloudcc-cli 管理触发器目录

不得手工创建或复制 `triggers/...` 目录，不得私自构造 `config.json`。

### 11.2 只能在 SOURCE 区域内写业务逻辑

AI 修改已有触发器时，只能修改：

```java
// @SOURCE_CONTENT_START
// @SOURCE_CONTENT_END
```

之间的内容。

不得破坏：

- 包路径
- 类名
- 目录结构
- `config.json`
- SOURCE 标记外的框架代码

触发器 SOURCE 区域必须保持薄入口；如果业务实现预计让触发器或单个服务类超过 1500 行，AI 必须先拆分为多个自定义类，再由触发器调用入口服务。禁止生成超过 2000 行的触发器或单个自定义类源码。

触发器文件的外层框架由 CLI 生成，`SOURCE_CONTENT` 标记必须位于 `CCTrigger` 构造函数内；发布到 `triggerSource` 的内容只能是薄入口可执行片段，不能声明 `class`、`interface`、`enum` 或 `record`。同一职责优先提取为调用的自定义类方法；独立或可复用职责必须通过 `cloudcc create classes <ClassName> <projectPath>` 创建单独的 CloudCC 自定义类，再由触发器做薄编排。publish 会在任何远程 validate/save 请求前阻断 SOURCE 中的命名类型并报告行号。

触发器生成或修改后可运行 `cloudcc format trigger <object/TriggerName> <projectPath> --write` 显式整理，并用 `--check` 只读复核。CLI 使用内置 Go 轻量格式器单次处理 4 空格缩进和同一行的普通语句，不启动 JVM，也不需要临时包装 SOURCE 片段。publish 会自动整理并写回本地触发器源码后继续远程 validate/save；格式整理异常仅以 `format_warning` 报告，不会替代或阻断真正的远程验证。

### 11.3 不得私改 `config.json` 的身份字段

尤其不要私自改动：

- `id`
- `apiname`
- `targetObjectId`
- `schemetableName`
- `triggerTime`

这些字段应通过创建、发布、拉取、云端同步保持一致。

旧版触发器包可能使用 `devid`（或 `devId`）保存线上记录 ID。发布时 CLI 按 `id`、`devid`、`devId` 的顺序解析：有效 `id` 始终优先，仅当 `id` 缺失或为空时才兼容旧字段；三者都不存在时才按新增触发器处理。跨环境复制旧包时仍需先确认该 ID 属于目标环境，不能把来源环境 ID 当作目标环境 ID。

### 11.4 必须保留 `userInfo` 上下文

所有 SDK 能力都应围绕当前上下文用户执行。

不得：

- 硬编码用户
- 绕过 `userInfo` 伪造“当前用户”
- 用固定时区或固定组织代替上下文

### 11.5 触发器里必须显式考虑递归风险

凡是触发器里再去更新当前对象、父对象、子对象、共享对象，都要先判断是否会再次触发相关逻辑。

AI 不能默认“更新一下没事”。

### 11.6 触发器里必须显式考虑幂等性

尤其是以下动作：

- 自动生成记录
- 自动发待办
- 自动发邮件
- 自动推送外部系统
- 自动创建共享

必须先判断是否已执行过，否则很容易重复生成、重复发送、重复推送。

判断方式必须收敛到业务键查询。`cquery*` 的 `expression` 是数据库侧过滤条件，不是“先查一批候选数据再由 Java 判断”的占位。禁止写成 `cquery("Object", "1=1")` 或 `cqueryByFields("Object", "1=1", ...)` 后循环比对；这类方法存在平台返回条数上限，默认通常为 5000 且可配置，大表上会漏掉 5000 条以后的重复数据。应使用 `cqueryByFields` 或 `pagedQuery`，把当前记录 ID、业务唯一键、状态、时间范围等条件放进 expression，并只返回 `id` 等必要字段。

但保存时普通字段查重不应默认写触发器。能用查重过滤器表达的对象内字段精确匹配、包含匹配、前/后 N 位匹配和条件范围，优先配置 `dupeCatcher`；下面的代码模式只适用于 `dupeCatcher` 无法覆盖的复杂兜底场景。

如果触发器需要处理多条记录、子表、明细、引用对象字段补齐或批量查重，必须先收集去重后的 ID/业务键，再用 `IN` 条件或分批查询一次性取回必要字段，构建 `Map` 后循环组装。禁止在每条记录循环中查询一次关联对象。

如果使用 `cqlQuery` 做联查或复杂查询，同样必须把当前业务键、当前记录排除条件、状态/时间边界和逻辑删除过滤一起下推到 CQL。平台删除业务数据默认是逻辑删除，普通触发器业务不得省略 `is_deleted = '0'`；多对象联查时每个别名都要加，例如 `a.is_deleted = '0' AND c.is_deleted = '0'`。

禁止写法：

```java
List accounts = cs.cqueryByFields("Account", "1=1", "id,tyshxydm,code");
for (int i = 0; i < accounts.size(); i++) {
    CCObject account = (CCObject) accounts.get(i);
    if (newTax.equals(account.get("tyshxydm"))) {
        trigger.addErrorMessage("Duplicate unified social credit code.");
    }
}
```

正确写法：

```java
String expression = "tyshxydm = '" + newTax.replace("'", "\\'") + "'";
Object currentIdObj = record_new.get("id");
if (currentIdObj != null && currentIdObj.toString().trim().length() > 0) {
    expression += " and id != '" + currentIdObj.toString().replace("'", "\\'") + "'";
}
List exists = cs.pagedQuery("Account", expression, "1", "1", "false", "id");
if (exists != null && exists.size() > 0) {
    trigger.addErrorMessage("Duplicate unified social credit code.");
}
```

### 11.7 涉及时间必须优先使用 `TimeUtil`

只要出现以下需求，AI 默认当成“有时区风险”处理：

- 当前时间
- 到期日比较
- 提醒时间
- 审批时间
- 统计周期
- 格式化时间字符串
