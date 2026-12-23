---
name: cc-customization-expert-msapi
version: 2.3.47-msapi
description: "CloudCC CRM/PaaS 实施与开发的 Go 离线技能。Strict MetadataService package: low-code operations require MetadataService."
---

# CloudCC CRM 实施专家技能 MSAPI v2.3.47-msapi

当前技能版本：`2.3.47-msapi`。分发名：`cc-customization-expert-msapi`。

- AI 编写自定义类、触发器或定时类前必须先运行
  `cloudcc capabilities highcode [projectPath] [keyword] --resource classes|triggers|timer`。该命令从经过完整性校验的
  真实 `cceg.jar` 编译包返回 JAR/版本、开放类型与方法、自动导入和源码上下文差异；它不是目标租户实时
  扫描，发布前仍以 setup-svc 远程 validate 为准。Fastjson 因动态编译不支持，不作为二开能力开放。

- 能力命令必须在 `cloudcc --help`、`cloudcc domain classes|trigger|timer`、三类 devguide、资源创建输出和
  生成源码注释中主动提示。定时类按真实 `PeakTemplate` 合同处理为与触发器类似的方法体片段：SOURCE
  不能写 import，可使用 `userInfo`、`cclogger` 和继承的 `CCService`。

- Classes 高代码指南以生产环境 `cloudcc.jar` / `cceg.jar` 为编译基线，修正 `CCService` 查询、动态消息、
  邮件和视图的 13 处参数差异，并补齐 `UserInfo`、`SendEmail`、`CCObject`、`ServiceResult` 与
  `cqlQuerySafe` 的实际可用合同。`ccopenapi-0.1.4.jar` 是项目侧编译门面；参数与返回合同以生产 JAR
  为基线，项目代码还必须遵守 `cqlQueryThrowException(String, String) throws Exception`，每个直接调用
  方法（包括私有辅助方法）都要捕获或声明受检异常。线上触发器模板和 `InjectionSystem` 保持不变。

- `masterDetailAdd` 一级 Domain 通过 MetadataService `1.2.38+` 提供候选发现、创建、更新、删除、全量排序、
  写后语义回读与补偿回滚。直接 UIAPI 和 Horizontal 通道失败关闭。

- Activity/Event/Task 迁移自定义字段通过 MetadataService `1.2.40+` 的
  `fields/upsert-activity-shared` 为独立字段 ID 原子分配或复用同一个 `tp_sys_task` 槽位；普通 fields
  分配保持对象级，调用方不得提交物理槽位。

- 自定义类拉取把本地 ID 作为可恢复提示，失效时按区分大小写的名称/API 名重新精确解析，并严格复核
  所有详情回包的 ID 与身份。损坏的本地 `config.json` 失败关闭；SOURCE 与配置先成对暂存，任一提交失败会恢复旧文件，新
  资源失败不会遗留半成品目录。

- 报表写入对齐 MetadataService `1.2.36+`：`mainobjectcolumnid` 只包含展示字段、业务行列分组和显式
  `totalrecord`；Matrix rows 写 `lengthwaysgroup*`、columns 写 `transversegroup*`；结构化分组清空未使用
  槽位，同时提供 `fields[]` 与 CSV 展示投影时必须有序一致。

- 自定义类线上读取对齐 setup-svc 真实契约：列表参数按 `ListVO` 白名单校验，详情只发送 ID，名称/API 名
  精确解析唯一 ID；`pull classes` 成对落地 SOURCE 与 `config.json`，本地内容不同时默认拒绝覆盖，审核后
  才可使用 `--force`。`pullList` 仅作为弃用别名保留。

- 字段持久化保留调用方提交的 `APINAME`，MetadataService `1.2.35+` 对所有字段类型统一使用
  `Locale.ROOT` 将服务端自有的 `SCHEMEFIELD_NAME` 转为小写；调用方不得直接提交该派生值。

- Pagecomponent 支持完整本地闭环：根目录 `<name>.vue` 优先，缺失时兼容历史
  `plugins/<name>/<name>.vue`；`cloudcc init/doctor pagecomponent-build` 管理不覆盖已有文件的锁定 Vue 2
  工作区，`cloudcc build pagecomponent` 和 `publish pagecomponent --build|--bootstrap` 负责构建、发布和回读。
  已有组件动态 `data()` 无法解析时保留线上 `vueData`。

- 从技能 `2.3.26` 开始，`triggerTime=approval` 的高代码触发器按 main-svc 实际执行链路提供上下文说明：
  不存在 `context`；可直接使用 `userInfo`、`record_old`、`record_new`、`cclogger` 和继承的 `CCService`
  方法。`record_new` 中审批键、各操作节点空值差异、执行用户与历史实际处理人的边界，以及参数化
  `cqlQuerySafe` 查询路径见 `cloudcc doc triggers devguide`。CLI 生成骨架包含同口径注释和最终批准最小示例。

MSAPI 表达式字段后缀由 MetadataService 解析。1.2.44 起，目标明确返回未配置时使用 `__c`；目标或身份缺失时按报错检查当前环境。详见 `cloudcc doc expressionSyntax devguide`。

## Provider 规则

- 关键信息布局使用一级 `compactLayout` Domain。写入前先查对象能力、当前布局和候选，再阅读 `cloudcc doc compactLayout devguide`。显式分配清除与安全删除要求 MetadataService 1.2.20+。Lightning UIAPI 仅验证 setup 分配投影。

- 公用小组必须使用一级 `publicGroup` Domain。成员只使用 `user`、`role`、`roleAndSubordinates`、`publicGroup` 四类。MSAPI create 可选提交不超过 20 位的根 `id`，内部行 ID 仍由服务端生成；MSAPI 支持 add/remove/replace、循环与漂移保护、删除引用保护，Lightning UIAPI 仅安全适配完整 replace，horizontal UIAPI 失败关闭。完整流程见 `cloudcc doc publicGroup devguide`。
- 角色必须使用一级 `role` Domain。写入前先读取 capabilities、候选和当前详情；MSAPI create 可选提交不超过 20 位的根 `roleId`，且不能与外部身份同传；移动使用独立 move，用户分配使用 add/remove/replace。不得提交 closure、gap、level、closure 行 ID、角色组 ID、审计字段或原始列。完整流程见 `cloudcc doc role devguide`。
- 队列必须使用一级 `queue` Domain。MSAPI create 可选提交不超过 20 位的根 `queueId`；成员、对象关系和生成视图 ID 仍由服务端生成。对象移除或删除前必须清理 owner 引用。完整流程见 `cloudcc doc queue devguide`。
- 客户与潜在客户公海池设置必须使用一级 `marketSea` Domain。先读取对象能力、候选、详情、持有上限、开关与删除影响；MSAPI 关系聚合事务执行，开关经 setup-service 补偿执行；Lightning UIAPI 强制写前合并和写后回读，Horizontal 失败关闭。完整流程见 `cloudcc doc marketSea devguide`。
- 搜索布局必须先运行 `cloudcc capabilities searchLayout <projectPath> <object>`，再对要修改的 section 运行 `cloudcc candidates searchLayout <projectPath> <object> <section>`；写入前阅读 `cloudcc doc searchLayout devguide`。六类 section 的字段和对象支持范围不得硬编码猜测。
- 选项列表字段（单选/多选）新增选项前，必须先读取目标字段的已有选项；引用全局选项列表时还须读取所绑定列表的已有值。按目标字段或列表及选项自然键去重，已有选项直接复用，不重复创建；提交内容须符合当前接口的增量或全量语义，全量更新必须保留已有选项。提交后必须回读，确认新增值存在、无重复且已有选项未丢失；回读不一致时不得宣告完成，也不得盲目重复提交。完整操作见 `cloudcc doc fields devguide`。

- 低代码元数据统一使用稳定的 CloudCC CLI 词汇和共享能力矩阵；高代码资源继续使用 CloudCC 原有 resource/API 通道。
- 执行模式从 `CLOUDCC_EXECUTION_MODE`、当前环境 `executionMode` / `execution_mode`、包默认值依次解析；仅支持 `auto`、`msapi`、`uiapi`。
- 技能包根目录默认带 Lightning `cloudcc-cli.config.json`。首次初始化先问平台是 `lightning` 还是 `horizontal`，未指定时必须保持 Lightning。Lightning 再区分公有云/私有云；横纵版运行 `cloudcc create project <name|.> --platform horizontal`，替换 `mainAppUrl`、`username`、`password` 占位值后运行 `cloudcc doctor platform` 和 `cloudcc doctor provider`。
- 横纵版可使用 `executionMode=auto|msapi|uiapi`；配置 MetadataService 后共享低代码、接口注册器完整元数据 CRUD、`dataIndex`、`dataBulk` 可走 MSAPI，常规 OpenAPI CRUD 走 `distributor.action`。横纵版低代码 UIAPI 禁止调用 main-app 历史 Jersey Resource：该接口族长期未维护，不能保证完整性。只有逐项验证过的 Struts Action 适配器才可开放；当前未适配的元数据动作全部在网络请求和 Lightning fallback 前失败关闭。尚未适配的高代码远程动作也不得回落到 Lightning 路由。
- 每次环境切换或首次写入前运行：`tools/bin/cloudcc doctor provider <projectPath>`。输出会明确所选 provider、原因、安全级别和目标 MetadataService/setup-svc 兼容性。
- `auto` 仅对已配置的 MetadataService 做 `GET /metadata/v1/capabilities` 只读探测；未配置时选择 UIAPI。已配置但不可用、认证失败或不兼容时失败关闭，绝不静默降级。
- MSAPI 原生提供服务端 plan/apply/changes/rollback；UIAPI 是直接 CloudCC UI/API 调用，不承诺服务端 ledger 或 rollback。不要把 UIAPI 补偿操作当作 MSAPI 回滚。

## 全局安装（Mac / Windows）

首次安装或移动技能目录后，在完整技能目录执行安装脚本；不要只复制单个二进制，否则自定义类编译器等配套资产可能无法找到。无需管理员权限，也不在线安装 CLI。

macOS（自动识别 Intel AMD64 / Apple Silicon ARM64，支持 zsh、bash）：

```bash
sh tools/install.sh
export PATH="$HOME/.local/bin:$PATH"
cloudcc --version
cloudcc doc list
```

安装器在 `~/.local/bin` 建立入口并幂等更新当前 shell 的用户启动文件；新终端自动生效。上面的 export 让当前终端立即生效。

Windows（在技能目录的 PowerShell 执行，自动识别 AMD64 / ARM64）：

```powershell
Set-ExecutionPolicy -Scope Process Bypass
& .\tools\install.ps1
cloudcc --version
cloudcc doc list
```

安装器在 `%LOCALAPPDATA%\CloudCC\bin` 创建启动器并配置用户 PATH；安装 PowerShell 会话立即可用，其他已打开的终端/应用需重启。只临时设置当前进程的脚本策略，不修改系统级执行策略或 PATH。

从 `2.2.107` 开始，Windows 全局启动器不再切换或恢复共享控制台代码页；CLI 在控制台中使用原生 Unicode 输出，重定向或管道仍保持 UTF-8。命令结束后输出会保留在 CMD/Windows Terminal 中。

包内 `tools/bin/cloudcc` 和 `tools\bin\cloudcc.cmd` 也会自动选择平台/架构，可不全局安装而直接运行。全局命令引用当前完整技能目录，正常原地升级后继续可用；移动目录后重新安装。重复安装不会重复增加 PATH，已有非受管同名文件会报错而不会被覆盖。Windows 技能路径不能包含 `%` 或换行。

## 文档索引与按需读取

文档内嵌在 CLI 中，无需项目配置、凭据或网络。先查询索引，再按需读取目标模块：

```bash
tools/bin/cloudcc doc
tools/bin/cloudcc doc list
tools/bin/cloudcc doc classes introduction
tools/bin/cloudcc doc classes devguide
tools/bin/cloudcc doc objects introduction
tools/bin/cloudcc doc user devguide
```

- `doc` 与 `doc list` 等价，列出全部文档模块、完整路径及 introduction/devguide 命令。
- `introduction` 用于理解功能定位、适用场景和能力边界；`devguide` 用于查询命令、参数、示例与操作流程。省略类型默认读取 devguide。
- 支持索引中的模块名、完整路径，以及能力目录中的资源名和别名，例如 `classes`/`class`、`objects`/`object`、`layouts`/`pagelayout`。旧命令 `cloudcc doc platform/classes devguide` 保持兼容。
- 方法论文档和业务 playbook 同样可用短名或完整路径，例如 `cloudcc doc projectGovernance devguide`、`cloudcc doc playbooks/serviceWorkOrder introduction`。
- 方案设计先读相关模块 introduction，实施前读 devguide；不要一次展开全部文档。索引覆盖多个平台及规划能力，是否可执行仍以具体文档、Domain 路由和目标环境检查为准。

## 必须保留

- 项目目录初始化、审计或新增路径前读取 `cloudcc doc projectLayout devguide`，先遵守项目 AGENTS/白名单，再用 `doctor project-layout` 只读检查。可选 `docs/project-layout.json` 登记路径职责；不得自动迁移客户项目。客户端脚本统一位于 `frontend/scripts/<objectApi>/<name>/`，内部操作工具位于 `tools/`。create 不覆盖已有资源，publish 只读取规范路径。

- 先运行 `tools/bin/cloudcc --version`，并使用技能包内置 `tools/bin/cloudcc`，不在线安装 CLI，不依赖全局 Node/npm。
- 方案设计前读取 `platform/overview`、`platform/capabilityMap`、`platform/standardCapabilities`；低代码变更先读取目标模块 `devguide`。
- 初始化或治理交付目录、创建跨模块长期规范、创建或评审业务/系统流程图前读取 `methodology/projectGovernance`，并遵守项目 `AGENTS.md` 指向的项目标准；项目标准只定义方法和质量门禁，不复制 FEAT、ADR、DevOps 或任务板事实。
- 初始化或治理项目最终文档、项目专用工具、数据/部署/培训/集成包等产出物前读取 `methodology/projectOutputs`；项目根 `outputs/` 只固定 README、索引和 manifest，不固定内容模板，approved/delivered 本地交付件必须记录 SHA-256，禁止凭据和真实客户数据。
- 初始化或治理端到端测试资产、分析变更影响、建议测试范围、记录人工范围决策或测试运行证据前读取 `methodology/testGovernance`；建议保持 advisory/non-blocking，人类 decision 是范围事实源，未执行测试不得标记通过或替代 UAT。
- 用户提出业务需求、功能需求、需求设计、方案设计或高代码需求时，默认先进入需求设计/方案设计模式：先识别业务目标、对象/字段、页面、流程、权限、数据质量、集成和批处理边界，再匹配平台标准低代码能力。总体原则是优先使用平台标准元数据解决需求问题；即便用户把需求归类为“写类”“写触发器”“写定时类”等高代码需求，也必须先告知哪些低代码能力可以实现或部分实现该需求，并给出低代码优先的推荐路径。只有低代码能力无法覆盖、需要外部集成/复杂编排/动态跨对象计算/历史数据治理等场景时，才进入高代码设计和源码生成。
- 任何业务需求或高代码需求都必须先做平台标准元数据能力匹配：字段类型、对象/字段配置、页面布局、验证规则、查重过滤器、工作流/审批、共享/权限、公式/汇总、自动编号、查找筛选、相关列表等低代码能力能满足时，默认必须优先使用这些平台标准元数据实现，并走 MetadataService scan/plan/apply/rollback 或对应低代码快捷命令；不得因为用户提到“写类”“写触发器”“写定时类”就直接生成 Java 代码。若用户把可低代码实现的事项归类为高代码需求，必须明确提示“该需求优先建议用 <具体低代码能力> 实现”，再说明是否仍需要少量高代码补充。
- 全局对象字段字典必须作为元数据处置决策表处理：先分类 `创建字段`、`复用标准字段`、`复用现有自定义字段`、`不建字段`、`迁移定位键`、`源编码映射`、`仅crosswalk`、`系统字段`、`全局选项集` 或 `待确认`，再按最终设计明确、结构化列明确、英文源字段 snake_case 规范化、中文拼音兜底、扫描匹配、人工确认的顺序确定 API。`待定`、空 API、占位 API、`待确认` 行以及非字段处置行不得进入 MSAPI fields plan。
- 高代码写入（classes、triggers、timer、script、html、staticResource、pagecomponent、customPage 等）不进入 MetadataService 元数据写域，继续走 CloudCC 原资源 API。
- 接口注册器属于低代码配置元数据：create/update/delete/query 走 MetadataService；Lightning 的 debug/logs/logDetail 保持 setup-svc 实时运行态通道，横纵版不开放这三个动作。高代码调用外部 HTTP 前读取 `platform/apiRegistrar devguide`，源码只使用已调试且为 `ACTIVE` 的 `apiCode`，不得硬编码 URL 或误用软件包标识 `apiName`。从技能 `2.2.33` 开始，接口注册器运行态调试/日志和高代码远程调用调整要求 MetadataService `1.1.41` 或更高版本，并建议 setup-svc `19.7.R8` 或更高版本；setup-svc 分支版本只做提醒，不按字符串直接阻断。
- 从技能 `2.2.39` 开始，会计年度 `fiscal-years` 纳入年度和下级会计季度：年度详情返回 `fiscalQuarters[]`，年度 spec 可嵌套 `quarters[]`，也可用 `createQuarter/deleteQuarter fiscalYear` 快捷命令；区域层级 `areas` 仅对齐 setup-web 使用的 `/api/area/queryTree`、`/api/area/saveArea`、`/api/area/DeleteArea`。用户管理 CLI 改用 setup-svc `/api/usermange/*`，删除语义为停用用户。
- 从技能 `2.2.40` 开始，CloudCC `accessToken` 自动刷新如果在 `/api/cauth/token` 失败，会立即返回接口失败原因并提示检查当前环境的 `cloudcc-cli.config.json` 配置，不再继续请求到只剩通用缺 token 错误。
- 从技能 `2.3.20` 开始，新增一级 Observability Domain `systemLog`，只读查询系统日志，直连 devconsole-svc：`cloudcc get systemLog <projectPath> <info|error> [encodedBodyJson|@file]` 对应 `/log/pc/systemInfoLog` 与 `/log/pc/systemErrorLog`。沿用标准 `baseUrl + devSvcDispatch + apiPath` 与 `{head,body}` envelope，`accessToken` 走 envelope head。仅限当前 token 所属组织，服务端强制最近 7 天窗口，info 日志另有 200 条上限；msapi/uiapi/universal 三包可用，横向版失败关闭。完整用法见 `cloudcc doc platform/systemLog devguide`。
- 从技能 `2.2.80` 开始，使用 `cloudcc domains` 查看一级 Domain 分类、后端和包可用性。`dataIndex`、`dataBulk` 是 MSAPI-only Data Extension Domain，要求 MetadataService `1.1.71`；UIAPI 在读取凭据和网络请求前拒绝，Universal 仅在选择 MSAPI provider 时允许。`openapi` 是 Integration Domain，直接调用 `api-svc`。
- 从技能 `2.2.85` 开始，Domain 发现采用能力组与叶子资源两层目录：`cloudcc domain metadata|highcode` 返回子资源，`cloudcc domain fields|classes` 返回别名、provider 路由、命令形式和文档；默认查询完全离线，不代表目标租户实时能力。
- 从技能 `2.2.86` 开始，CLI 增加横纵版只读基础：`platformMode` 缺省严格按 `lightning` 处理，只有显式 `horizontal` 才进入横纵版；`cloudcc doctor platform` 检查目标、认证状态和能力，`query openapi` 支持只读查询；其他横纵版远程操作必须在 Lightning fallback 前失败关闭。现有 Lightning JSON/accessToken 请求契约不得变化。
- 从技能 `2.2.87` 开始，PC 页面布局可通过 `type=customPage`、`customPageId`、`pageApi` 引用已经存在的自定义页面。该布局项必须独占一个单列分组，支持 `detail pagelayout` 规范化回读、更新复用和布局克隆；旧 `LIGHTNINGPAGE_` 输入仅作兼容。要求 MetadataService `1.1.75` 或更高版本，完整用户参数和命令见 `cloudcc doc platform/pagelayout devguide`。
- 从技能 `2.2.88` 开始，横纵版可通过 MetadataService 执行共享低代码、`dataIndex` 和 `dataBulk`，并通过 main-app 执行常规 OpenAPI CRUD；报表/仪表板写入保持失败关闭。
- 从技能 `2.2.89` 开始，横纵版接口注册器支持 MSAPI 完整元数据 CRUD；接口注册器 UIAPI 管理和运行态动作不支持，默认平台仍为 Lightning。
- 技能 `2.2.90` 明确收紧横纵版限制：不得使用 main-app `/api/*` 历史 Jersey Resource 作为低代码 UIAPI，包括曾验证可达的对象、应用、记录类型、对象视图、页面布局、币种和会计年度接口。可达不等于完整或受维护；这些动作在独立 Struts Action 契约完成前统一失败关闭。MSAPI、`distributor.action` OpenAPI 和 Lightning 行为不受影响。
- 技能 `2.2.90` 同一横纵版兼容功能继续补齐高代码：显式 `platformMode=horizontal` 时，类、触发器、定时类、VisualPage、静态资源和横纵版独有 `customComponent` 使用 main-app Struts Action 与登录会话；Lightning 路由保持原样。横纵版不使用 devconsole，不把 Lightning `customPage/pagecomponent` 契约套到 VisualPage/customComponent，也不增加 script、html 或 MCP 支持。写操作只按 HTTP 2xx/3xx 报告 `submitted`，不解析 JSP 业务标志或做权威回读；网络错误、超时、4xx/5xx 才失败。
- 从技能 `2.2.91` 开始，上述六个横纵版高代码 domain 在同一 Action 会话内按自然键精确恢复 publish ID、调用详情确认并原子回写本地配置。ID 解析不读取 JSP 业务成功标志，不改变 HTTP 2xx/3xx 的 `submitted` 判定；未解析到唯一 ID 时仅输出 `idResolution=unresolved` 且不写配置。触发器和定时类首次发布会固化稳定 `apiname`，静态资源使用 `staticResource/<name>/config.json` 保存 ID。
- 从技能 `2.2.92` 开始，Lightning 接口注册器支持 POST-only SOAP/原始 XML 调试与高代码编译：CLI 在发网前校验 `contentType=XML`、POST 和非空原文，日志显示会脱敏 XML 敏感元素/属性，离线编译包包含支持 `CCRemoteClient.ContentType.XML` 的新版 `cloudcc.jar`。SOAP 1.1 默认 `text/xml;charset=UTF-8`，SOAP 1.2 由调用方覆盖 Content-Type；完整用法必须先读 `platform/apiRegistrar devguide`。MetadataService CRUD 和横纵版 `debug/logs/logDetail` 限制不变。
- 从技能 `2.2.98` 开始，Lightning 接口注册器的 POST JSON 调试支持 `["xxx"]` 等根数组：CLI 要求 `requestBody` 为字符串、在发网前校验 JSON 并保持原文不重排。自定义类使用只含字符串键 `"__rawBody"` 的参数 Map；触发器和定时类通过该封装类复用同一约定。现有 `cloudcc.jar` 的 `execute(...)` 签名足够编译，不引用 JAR 中不存在的 `RAW_BODY_PARAM` 常量，也不刷新 JAR。完整示例见 `platform/apiRegistrar devguide`。
- 从技能 `2.2.99` 与 MetadataService `1.1.85` 开始，MSAPI `fieldTracking` 对已有候选字段的追踪配置不限制数量，也不读取或校验公有云 `FIELD_TRACK / RES010`；字段资格、系统管理字段保护、apply 漂移、完整替换与回滚保持不变。Lightning UIAPI 的限制由 setup-service 决定。
- 从技能 `2.2.100` 与 MetadataService `1.1.86` 开始，MSAPI `J` 长文本字段省略长度时仍默认 32000，显式 `schemefieldLength` 可设为 1～131072，并继续使用 `clob_fieldN`；setup-service 与 setup-web 的限制不在本次改造范围内。
- 从技能 `2.2.101` 与 MetadataService `1.1.87` 开始，`ccchat` 是全局设置与对象微贴跟踪的唯一一级 Domain。MSAPI 由 MetadataService 审计并调用 setup-service 权威执行，Lightning UIAPI 直连既有接口，horizontal UIAPI 失败关闭；Mongo 路由仍归 setup-service，数据归档不在范围内。完整用法见 `cloudcc doc ccchat devguide`。
- 从技能 `2.2.104` 与 MetadataService `1.1.88` 开始，MSAPI 存储字段从目标对象实际物理列中选择数字序最小的空槽；`J` 与 `A` 共享真实 `clob_fieldN` 池，`J` 不再受固定条数限制，槽位耗尽、错族、越界和 apply 漂移均失败关闭。Lightning setup-service/setup-web 的既有限制保持不变。
- 从技能 `2.2.108` 与 MetadataService `1.1.91` 开始，公式字段严格执行公开类型契约：返回类型仅 `S/c/D/F/N/P/U/L`；可选末端引用类型仅 `S/U/P/c/N/D/F/L/Q/B/X/E/H/V/IMG/SCORE/MR`；`Y/M` 仅用于关系路径。已有公式和累计汇总字段可读取、可在未修改公式定义时原样保留，但不能作为新建或变更公式的操作数。先用 `cloudcc candidates fields` 获取目标环境候选与排除原因，完整流程见 `cloudcc doc fields devguide`。
- 从技能 `2.2.109` 与 MetadataService `1.1.92` 开始，`lookupFilter` 是独立 MSAPI Domain，支持列表、详情、候选、创建、更新、停用、清空和删除；同一友好模型也可嵌入 `fields.lookupFilter`，在创建或更新 `Y/M/MR` 关系字段时一起提交。省略表示保留，`enabled=false` 表示停用并保留条件，`clear=true` 表示停用并删除条件。完整流程见 `cloudcc doc lookupFilter devguide`。
- 从技能 `2.2.110` 与 MetadataService `1.1.93` 开始，`dataIndex` 删除必须先用 `plan-delete` 返回目标、风险、数量、challenge 和指纹，再由具备独立 approve scope 的人工操作方调用 `approve-delete`。主键和唯一索引硬阻断；名称前缀、未纳管和平台默认属性只作为风险标签。计划在批准前返回有界表数据量，超过默认 1,000,000 行的可配置阈值时提示 `CAUTION_LARGE_TABLE`；`tableRowCountExact=false` 表示至少该数量。旧 `optimize --confirm` 不再删除，所有删除逐项记录事件并回读。
- 从技能 `2.2.112` 与 MetadataService `1.1.94` 开始，MSAPI 新建字段强制保证系统管理员简档 `aaa000001` 的字段权限为可见且非只读。省略管理员时自动补齐，显式传入限制值或重复行时统一校正并去重；批量字段在字段项未配置权限时继承根级权限，地址/地理位置复合子字段应用同一规则。普通更新省略权限时仍保持非破坏性；加密可见权限继续独立配置。
- 从技能 `2.2.113` 与 MetadataService `1.1.95` 开始，`lookupFilter` 使用与运行时一致的类型化操作符契约，补齐 `startsWith`、`in/notIn`、`isNull/isNotNull`，并修正 `lessOrEqual=m`、`greaterOrEqual=h`。`candidates` 返回逐字段可用操作符、排除原因和选项键；友好输入与旧 `conditionVals` 统一校验，选项标签归一化为存储键，自关联歧义失败关闭。使用前必须阅读 `cloudcc doc lookupFilter devguide`。
- 从技能 `2.2.93` 开始，字段公式文档以 setup-svc 实际 SQL 执行链路为准：不再把独立 JavaScript 表达式引擎的 `VALUE/TODAY/ADDDAYS/...` 当成字段公式内建函数，改为记录 MySQL 原生写法及目标库已安装的 `to_char/to_date/to_number/trunc`、`to_mcode/to_mlang/to_mlang_type`。MetadataService `1.1.77` 会为 MySQL HYPERLINK 生成 `concat(...)`，并在计划阶段对目标数据库执行只读预检。
- 从技能 `2.2.94` 开始，自定义设置字段新增/修改统一走 MetadataService 局部更新：字段标签按 `relationId + type + country` 插入或更新并保留已有语言行 ID，布局采用非破坏式补齐并复用空父 ID 的 setup-svc 根布局，无效布局策略、更新 0 行或自然键歧义会失败；CLI 用户文档只保留真实可用的 plan/apply/readback 命令。需要 MetadataService `1.1.80`。
- `fieldDependency` 的完整用户入口是 `cloudcc doc fieldDependency`：先查询 candidates 和当前配置，再使用同一套字段对/JSON spec 命令；MSAPI 写入只生成 plan 并支持 changes/rollback，Lightning UIAPI 直接提交，horizontal UIAPI 失败关闭。自定义模式的 `mappings` 是完整替换，空数组不同于 delete；全局模式禁止携带 mappings。
- 生成横纵版页面前必须读取 `platform/visualPage devguide`，明确页面入口、对象字段、权限、空态/错误态、分页、移动端和静态资源/组件依赖，再生成 `visualpage/<name>/<name>.jsp`。文件虽使用 `.jsp` 扩展名，但必须以自闭合 `<cc:page ... />` 开始并使用平台 `cc` 标签 DSL 与 HTML，禁止 JSP directive、scriptlet 和 JSP namespace 标签；标准布局能满足时仍优先低代码，复杂业务下沉自定义类。
- 生成横纵版自定义组件前必须读取 `platform/customComponent devguide`。必须明确它是 `<cc:component>` DSL 而非 Lightning Vue pagecomponent，完整描述输入输出、查询边界、转义、多实例 DOM/JavaScript 命名空间和依赖；禁止原始 JSP scriptlet、JSP namespace 标签、嵌套组件、凭据、binding/token、固定租户 URL、全表查询和循环内查询。
- 从技能 `2.2.81` 开始，普通业务数据查询、新增、修改、删除和 upsert 统一使用 `openapi`，标准 CRM 对象和自定义对象都支持。`dataBulk` 仅用于大批量数据导入、初始化和离线批处理，不适用于日常业务场景；`dataIndex` 仅用于数据库索引优化；对象、字段、页面、权限和流程等平台二开配置使用对应元数据 Domain。
- 从技能 `2.2.83` 开始，`openapi` 增加已有业务记录附件上传绑定与提交审批：`uploadAttachment openapi` 流式调用 api-svc `/api/file/upload` 后自动调用 `/api/file/bind`，绑定失败保留 `fileContentId/fileinfoid` 且不自动删除；`submitApproval openapi` 调用 `/api/approval/submitApproval`，要求真实 `relatedId`，可选 `fprId/comments/appPath`，`Manual` 响应要求补有效 `fprId` 重试。两项能力均不进入 MetadataService plan/apply。
- 从技能 `2.2.41` 开始，`cloudcc get/getList view` 统一作为对象视图列表查询，可传对象 ID/API 名/前缀或 JSON filter；`detail/editInfo view` 才按 viewId 查详情。字段文档明确 `P`、`c`、`N`、`LT` 的 create/update/upsert 精度规则为 `length + decimalPlaces <= 18`，历史非法字段需要先修复字段定义，CLI 不自动缩短字段。
- 创建页面布局不传 `sourceLayoutId` 且不传 `sections/buttons/layoutButtons/relatedLists` 时，MetadataService 根据对象元数据自动生成字段分区、详情页按钮和真实入向关系相关列表，基础短字段优先进入双列 `基本信息` 并均衡排布。`contentMode=auto|explicit|clone|blank` 分别用于自动补齐、完全手工、精确源布局复制和真正空白；显式空数组禁止该类别自动补齐，`sourceLayoutId` 不会默认选择第一个布局。创建/复制默认不分配；显式 `--assign` 后，`--profile` 和 `--record-type` 均可重复，省略简档表示全部简档，省略记录类型表示主类型，`--include-main-record-type` 可把主类型加入显式记录类型。已有布局仍使用 `cloudcc assign pagelayout`。创建/复制原子分配、相关列表按钮复制和跨对象复制保护要求 MetadataService `1.1.74` 或更高版本。`detail pagelayout` 的 `content` 使用可直接复用的 CLI 参数名，相关列表固定回读 `objectId`、`fieldId`、`relatedListType`、布尔值 `show`、`seq`、`fields` 和 `buttons`。
- 从技能 `2.2.43` 开始，币种管理 `currencies` 纳入 MetadataService 低代码域：支持币种列表/详情/可新增币种/高级汇率读取，固定币种新增/修改/启停/汇率维护，高级多币种开关，dated rate 新增/修改/删除，以及要求显式 `rates[]` 的公司本位币变更计划。
- 从技能 `2.2.44` 开始，验证规则 CLI 用户级文档按 setup-service `validateFunction` 实际函数补充运算符和函数说明，示例使用服务端实际存在的 `ISNULL`，不把 `ISBLANK` 或前端面板中未确认的 `PRECISE*` 函数作为验证规则能力承诺。
- 从技能 `2.2.75` 开始，验证规则创建、计划和显式校验会在提交计划前读取目标字段及动态 `$User.<schemefieldName>` 用户字段，并使用技能包内置 cceg 编译表达式；失败时不创建计划。`platform/validationRule` 用户文档只描述 CLI 能力和使用方法，不再暴露内部实现说明。
- 从技能 `2.2.76` 开始，报表与仪表板写入要求 MetadataService `1.1.68` 或更高版本：仪表板普通更新只修改根记录，显式 `replace/upsert` 才按集合三态替换组件；报表子集合也按省略保留、空数组清空、非空数组替换处理。Matrix 最多持久化 2 个行分组，显式启用的 `totalrecord` 可进入 `mainobjectcolumnid`，报表删除在 plan/apply 两阶段阻断仪表板引用并完整清理所属行；`2.3.34` 起以顶部的展示投影契约为准。
- 从技能 `2.2.77` 开始，查找关系和主详关系自动生成反向相关列表时要求显式 `childrelationName`，并要求 MetadataService `1.1.69` 或更高版本：相关列表按 setup-svc 写入 `relatedlist_type=custom`，新建相关列表、默认列和多语言记录使用 `aee`、`afa`、`bcb` 前缀；历史错误类型的关系行按布局、对象和字段自然键复用并在审核后的 plan/apply 中收敛，禁止通过修改 setup-svc 查询来兼容错误数据。
- 从技能 `2.2.47` 开始，公式字段创建要求 MetadataService `1.1.51` 或更高版本：调用方只传 `formulaText` / `formulaType`，MetadataService 按目标对象字段元数据生成 `executeExpression`，自动派生跨对象公式依赖写入 `tp_sys_relevance`，并在缺对象、缺字段、缺 `$User` 字段或关系字段缺 lookup 目标时于计划阶段返回明确原因。
- 从技能 `2.2.51` 开始，接口注册器运行态 `debug`、`logs`、`logDetail` 的 CLI 输出会在展示前脱敏常见 Token、Authorization、Cookie、Secret、Password、API Key 等敏感值，包括字符串形式请求/响应体中的常见鉴权片段。
- 从技能 `2.2.52` 开始，CLI 对 `/api/cauth/token` 获取的 CloudCC `accessToken` 增加过期前缓存失效、token 错误识别、自动刷新和原请求重试；setup-svc/api-svc、customPage/pagecomponent devconsole envelope、triggers/classes/timer 发布辅助调用、high-code scan 和 MetadataService 401/invalid_token 都会在 token 被拒绝时给出明确刷新结果或配置检查提示。
- 从技能 `2.2.54` 开始，页面布局 CLI/MSAPI 支持 setup-web 详情页的全部布局能力：PC 页面布局、移动页面布局、行式布局、悬停布局和动态页面布局规则；动态布局支持规则、主条件、二级条件、触发动作、启停和删除计划，要求 MetadataService `1.1.54` 或更高版本。
- 从技能 `2.2.55` 开始，`cloudcc --help` 明确展示用户管理的完整 setup-svc 直连动作，包括查询列表、视图、新增/编辑表单、详情、创建、更新、停用、重置密码、解锁、解绑 MFA 和发送邮件；命令级回归测试同步覆盖这些 `/api/usermange/*` 路由和请求体包装。
- 从技能 `2.2.56` 开始，菜单创建未传简档或应用选择时默认展开当前租户全部 `tp_sys_profile` 和 `tp_sys_app`：全部简档写入启用的菜单可见性且 setup-svc `tabState=show`，全部应用写入 `tp_sys_app_tab`；显式简档状态按 setup-svc 三态字符串 `show`、`hidden`、`close` 传入；只有显式传入简档或应用集合时才限制到指定范围，要求 MetadataService `1.1.55` 或更高版本。
- 字段创建通常省略 `id`，由 MetadataService 生成 setup-svc 兼容 ID；显式自定义字段 ID 必须匹配 `^ffe[A-Za-z0-9]{17}$`。历史错误前缀、长度、下划线或非法字符使用 `cloudcc audit fields` 只读检查，再用 `cloudcc repair fields` 生成 `repair-id` 计划并显式 apply；禁止脚本直接更新租户元数据表。严格校验和修复要求 MetadataService `1.1.73` 或更高版本。
- 从技能 `2.2.58` 开始，按钮 CLI 用户级文档以 MetadataService JSON spec 作为创建入口；自定义按钮 `event` 对齐 setup-web/setup-svc 的四种类型：`lightning`（界面显示 `template`）、`lightning-script`、`lightning-url`、`URL`（界面显示 `url`）。单个按钮创建和 `buttons[]` 批量创建使用同一套字段；`URL` 按钮使用 `url` 填写跳转地址并由 MetadataService 同步写入 `url` 与 `functionCode`。该能力要求 MetadataService `1.1.57` 或更高版本。
- 从技能 `2.2.59` 开始，高代码本地/线上创建补齐用户常用入口：`cloudcc create trigger|triggers <encodedJson|@file>` 在项目根执行时会使用当前目录作为项目路径并保存触发器元数据，不再把编码 JSON 当目录名；未传 `triggerSource` 时自动补一行无业务逻辑注释，避免 setup-svc 对空源码抛出异常；`cloudcc create plugin|plugins <name>` 作为 `pagecomponent` 兼容别名，并把驼峰/下划线名称规范化为小写连字符组件目录。
- 从技能 `2.2.60` 开始，高代码发布严格优先使用当前 `id`；仅当 `id` 缺失或为空时才兼容旧包的 `devid` / `devId`，三者都不存在时才按新增处理，避免旧触发器、类或定时类被误判为新增并触发 API 名唯一键冲突。
- 从技能 `2.2.61` 开始，高代码 Java 源码实行一个文件一个顶级资源类：自定义类只能包含与资源同名的一个 `public class`，禁止在其后追加包级 `class` / `interface` / `enum` / `record`；触发器和定时类 SOURCE 片段不得声明命名局部类型。同一职责优先拆为私有方法，独立或可复用职责必须通过 `cloudcc create classes <ClassName>` 创建新的 CloudCC 自定义类。小型 `private static` 嵌套数据载体可以保留，但默认不生成，不能承载查询、写入、远程调用或完整业务流程。`validate classes` 和 publish 本地门禁会阻断不合规结构并报告类型名与行号。
- classes、trigger、timer Java 源码采用 CLI 内置 Go 轻量格式整理，单次处理 4 空格缩进、Tab、LF、行尾空白和安全的同一行普通语句，不启动 JVM、不携带 formatter JAR、不调整 import/Javadoc/复杂表达式，也不包装 trigger/timer SOURCE 片段。显式整理使用 `cloudcc format <classes|trigger|timer> <name> [projectPath] --write`，只读复核使用 `--check`，项目级扫描使用 `cloudcc format highcode [projectPath] --check`。publish 会尽力整理并写回；整理异常只报告 `format_warning`，真正的结构、编译和远程 validate 门禁仍负责阻断无效源码。
- 从技能 `2.2.72` 开始，`cloudcc create trigger <objectApi/TriggerName>` 是主用本地创建方式，生成 `backend/triggers/<objectApi>/<TriggerName>` 和真正的 `CCTrigger` 外层类，SOURCE 标记固定放在构造函数内，并把对象 API Name 写入 `config.json.schemetableName`；扁平 `<TriggerName>` 仍兼容。目录和 `schemetableName` 都不是对象 ID，触发器权威归属仍以 `targetObjectId` 为准，触发时机以 `triggerTime` 为准；未绑定骨架在 publish 网络请求前失败。定时类不属于业务对象，由 `scheduleJob.prgid` 绑定运行。
- 从技能 `2.2.73` 开始，触发器和定时类本地骨架镜像平台提供的 `userInfo`/`cclogger` 上下文：触发器和定时类 SOURCE 可以直接记录日志，复杂业务仍应下沉到自定义类；模板保留本地兼容 import，发布时继续由平台高代码模板提供真实运行时上下文。
- 从技能 `2.2.65` 开始，Lightning 仪表板创建按完整聚合处理：可在一个 MetadataService `dashboards create` 计划中写入可选的 `lightningdashboard` 文件夹、仪表板根、最多 15 个组件及筛选条件；`get/getList/detail dashboard` 固定读取 MetadataService 仪表板端点，`runtime dashboard` 只读核验指定用户/角色/简档的目录可见性。该能力要求 MetadataService `1.1.60` 或更高版本；`recentDashboard` 为空只代表最近访问状态，不能作为创建失败依据。
- 从技能 `2.2.66` 开始，简档标准创建必须使用真实回读的 `copyFromId` / `copyFromProfileId` 复制来源简档；只有明确需要无权限模板时才使用互斥的 `blank=true`。简档更新只允许通过目标简档下已存在的 infoset ID 修改状态，不补建缺失权限，也不接受旧 UI 字符串或关系身份字段。该能力要求 MetadataService `1.1.61` 或更高版本。
- 业务数据批量作业使用一级 `dataBulk` Domain，按对象/字段元数据直接写物理表，不执行验证规则、触发器、查重过滤器、共享规则或工作流。
- 从技能 `2.2.53` 开始，验证规则 CLI 用户级文档说明 `$User.id`、`$User.name`、角色、简档和联系信息等常用属性，并保留 `$User.<schemefieldName>` 动态用户对象字段能力。
- 从技能 `2.2.50` 开始，记录类型详情的选项列表值分配纳入 MetadataService：`saveDependency/assignPicklistValues recordType` 生成 `record-types save-dependency` 计划，对齐 setup-svc `/api/recordType/saveDependency` 的所选值全量替换、未选旧值删除和默认值设置语义，要求 MetadataService `1.1.52` 或更高版本。
- 高代码发布前先读 `cloudcc doc platform/classes|triggers|timer devguide` 或 `platform/almRelease devguide`。Lightning 从技能 `2.2.7` 开始建议 setup-svc `19.3.R20` 或更高版本：classes 执行本地编译、目标 setup-svc validate、最后 save，triggers/timer 执行目标 setup-svc validate、最后 save，并返回 validate 失败详情。横纵版不调用 setup-svc 高代码接口：classes 保留本地编译/结构门禁，classes/triggers/timer 随后提交 main-app Struts Action，并只按 HTTP 2xx/3xx 报告 `submitted`。两种平台的高代码发布都不要求 MetadataService 版本门槛。
- 从技能 `2.2.38` 开始，classes/triggers/timer 创建时默认发送 setup-svc 自定义代码 `version=3`；更新时先读取目标 detail，优先沿用线上记录的 version，线上 version 为空按旧版 `2` 处理，再 validate/save，并在保存后把线上 ID/version 写回本地 `config.json`，避免旧本地配置把线上版本 3 降级。
- 能力矩阵在 `capability-matrix.json`。`adapter` 表示已有 UIAPI 适配通道；`requires_adapter` 表示该 UIAPI 操作当前必须失败关闭，不能改走 MetadataService。

## 常用命令

```bash
tools/bin/cloudcc --version
tools/bin/cloudcc doctor provider /path/to/project
tools/bin/cloudcc doctor project-governance /path/to/project
tools/bin/cloudcc init project-outputs /path/to/project demo-crm
tools/bin/cloudcc doctor project-outputs /path/to/project
tools/bin/cloudcc init test-governance /path/to/project demo-crm
tools/bin/cloudcc advise testing /path/to/project @change.json
tools/bin/cloudcc decide testing /path/to/project @decision.json
tools/bin/cloudcc record testing /path/to/project @run.json
tools/bin/cloudcc doctor test-governance /path/to/project
tools/bin/cloudcc doc platform/overview introduction
tools/bin/cloudcc doc platform/apiRegistrar devguide
tools/bin/cloudcc doc methodology/projectGovernance devguide
tools/bin/cloudcc doc methodology/projectOutputs devguide
tools/bin/cloudcc doc methodology/testGovernance devguide
tools/bin/cloudcc doc methodology/deliveryPlan devguide
tools/bin/cloudcc create project demo-cloudcc
tools/bin/cloudcc create object /path/to/project '<provider-specific object input>'
tools/bin/cloudcc plan msapi /path/to/project objects @object.json create
tools/bin/cloudcc apply msapi /path/to/project <planId>
tools/bin/cloudcc domains
tools/bin/cloudcc domain metadata
tools/bin/cloudcc domain classes
tools/bin/cloudcc doc platform/openapi introduction
tools/bin/cloudcc create openapi /path/to/project '{"objectApiName":"Account","data":[{"name":"Example account"}]}'
tools/bin/cloudcc uploadAttachment openapi /path/to/project <recordId> <filePath> '[optionsJson|@file]'
tools/bin/cloudcc submitApproval openapi /path/to/project '{"relatedId":"<recordId>","comments":"请审批"}'
tools/bin/cloudcc schema dataBulk /path/to/project Account
tools/bin/cloudcc submit dataBulk /path/to/project Account INSERT @accounts.json --format json --wait --output-dir ./bulk-results
tools/bin/cloudcc status dataBulk /path/to/project <jobId>
tools/bin/cloudcc results dataBulk /path/to/project <jobId>
tools/bin/cloudcc publish classes ExampleClass /path/to/project
tools/bin/cloudcc format classes ExampleClass /path/to/project --write
tools/bin/cloudcc format highcode /path/to/project --check
```

MSAPI 的 `plan/apply/changes/rollback`、setup-svc parity replay、用户管理和报告/字段/会计年度/区域/币种等详细命令使用 `cloudcc --help` 与内置 `platform/*` 文档。UIAPI 模式下仅使用已适配的低代码资源命令；未适配域会返回明确错误。

## 业务数据 Bulk API

普通业务记录 CRUD 使用 `openapi`，标准 CRM 对象和自定义对象的命令相同。`cloudcc schema dataBulk <projectPath> <object>` 先查询可写字段、示例、自动编号状态和 `maxInlineRecords`；`cloudcc submit dataBulk <projectPath> <object> <operation> <recordsJson|@file> [--format json|ndjson|csv] [--external-key-field <apiName>] [--chunk-size <n>] [--wait] [--output-dir <dir>]` 仅用于大批量数据导入、初始化和离线批处理；使用 `status/results/resume/retry/cancel dataBulk` 管理作业。

Bulk API 是业务数据直连式导入能力，不走 MetadataService plan/apply，不执行验证规则、触发器、查重过滤器、共享规则或工作流。系统字段、逻辑删除字段、owner/create/modify 字段和自动编号由服务端管理。导入文件只能包含 write-schema 中标记为 `DIRECT_WRITABLE` 的字段；`INSERT` 和 `UPSERT_BY_EXTERNAL_KEY` 不允许传 `id`，`UPDATE_BY_ID`/`DELETE_BY_ID` 必须传真实回读的 `id`，`DELETE_BY_ID` 每行只能包含 `id`。

服务端默认关闭 Bulk API，必须显式配置 `MDS_BUSINESS_DATA_BULK_ENABLED=true`。使用 CloudCC accessToken 时，默认 scope 需要在保留 `metadata:read,metadata:plan` 的基础上追加 `data:bulk:read,data:bulk:write`；执行 `DELETE_BY_ID` 还需要 `data:bulk:delete`。

直接调用 MetadataService 时，使用 `GET /metadata/v1/data/objects/{selector}/write-schema` 查询可写字段；`POST /metadata/v1/data/bulk/jobs` 提交 JSON job，body 示例：`{"object":"Account","operation":"INSERT","records":[{"name":"A"}]}`；`POST /metadata/v1/data/bulk/jobs/ndjson?object=Account&operation=INSERT` 使用 `application/x-ndjson`；`POST /metadata/v1/data/bulk/jobs/csv?object=Account&operation=INSERT` 使用 `text/csv`；`GET /metadata/v1/data/bulk/jobs/{jobId}` 查状态；`GET /metadata/v1/data/bulk/jobs/{jobId}/results` 查逐行结果；`POST /metadata/v1/data/bulk/jobs/{jobId}:resume|:retryFailed|:cancel` 管理任务。CloudCC accessToken 通过 `accessToken` header 或 `Authorization: Bearer <token>` 传入。

默认单次 inline 记录数受 MetadataService `MDS_BUSINESS_DATA_BULK_MAX_INLINE_RECORDS` 限制，默认 200。服务端使用 `MDS_BUSINESS_DATA_BULK_BATCH_SIZE` 控制 job 内批量写入大小，使用 `MDS_BUSINESS_DATA_BULK_WORKER_CONCURRENCY` 控制同一服务实例的 Bulk worker 并发；大批量 `INSERT` 必须走服务端批量 DML，而不是逐行事务。CLI 会读取 `write-schema.maxInlineRecords`，超过限制或传入 `--chunk-size` 时自动分片提交多个 job 并等待结束；`--output-dir` 生成 summary/success/failed JSON 文件，终端只输出聚合摘要。直接调用 MetadataService 时由调用方按 `maxInlineRecords` 自行分片；超限会返回 `bulk_inline_limit_exceeded`。
