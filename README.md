# cc-customization-expert-msapi v2.3.45-msapi

编码前先运行 `cloudcc capabilities highcode [projectPath] [keyword] --resource classes|triggers|timer`，查询随真实
`cceg.jar` 编译包验证过的 JAR/版本、开放类型与方法、自动导入及源码上下文差异。该清单不是目标租户实时
扫描，发布前仍以 setup-svc 远程 validate 为准；Fastjson 因动态编译不支持，不作为二开能力开放。
命令会在帮助、Domain、三类 devguide、创建输出和生成源码注释中主动提示；定时类按真实 PeakTemplate
作为与触发器类似的方法体片段处理，SOURCE 不能写 import。

Classes 高代码指南现在以生产环境 `cloudcc.jar` / `cceg.jar` 为权威基线，修正 `CCService` 查询、动态消息、
邮件和视图的 13 处参数差异，并补齐 `UserInfo`、`SendEmail`、`CCObject`、`ServiceResult` 与
`cqlQuerySafe` 的编译合同。`ccopenapi-0.1.4.jar` 继续作为项目侧编译门面；参数与返回合同以生产 JAR
为基线，项目代码还必须遵守 `cqlQueryThrowException(String, String) throws Exception`，每个直接调用
方法（包括私有辅助方法）都要捕获或声明受检异常。线上触发器模板和 `InjectionSystem` 保持不变。

`masterDetailAdd` 一级 Domain 通过 MetadataService `1.2.38+` 管理主从录入设置，并提供计划、写后回读和
补偿回滚。运行 `cloudcc doc masterDetailAdd devguide` 查看完整契约。

Activity/Event/Task 迁移自定义字段通过 MetadataService `1.2.40+` 的 `fields/upsert-activity-shared`
为独立字段 ID 统一分配或复用 `tp_sys_task` 槽位；普通字段分配行为不变。

自定义类拉取支持失效本地 ID 的区分大小写精确名称/API 名恢复，并严格核对所有详情回包身份。损坏配置失败关闭；
SOURCE 与配置先成对暂存，提交失败会恢复旧文件且不遗留新建半成品。

报表写入对齐 MetadataService `1.2.36+`：`mainobjectcolumnid` 只包含展示字段、业务行列分组和显式
`totalrecord`；Matrix rows/columns 按原生存储方向落库，结构化分组清空未使用槽位，同时提供
`fields[]` 与 CSV 展示投影时必须有序一致。

自定义类线上读取对齐 setup-svc 真实契约：`get classes` 校验列表筛选与分页，`detail classes` 只按唯一
ID 请求，`pull classes` 可按 ID、精确名称或 API 名成对落地 SOURCE 和配置；本地内容不同时默认拒绝覆盖，
审核后才可使用 `--force`。

字段持久化在 MetadataService `1.2.35+` 中保留调用方 `APINAME` 原值，并将服务端自有的
`SCHEMEFIELD_NAME` 按 `Locale.ROOT` 统一转为小写；调用方不应直接提交物理字段名。

Pagecomponent 支持根入口优先、历史 `plugins/<name>/<name>.vue` 回退，以及可选的锁定 Vue 2
`init/doctor/build/publish --build|--bootstrap` 构建发布闭环；已有组件解析动态 `data()` 失败时保留线上
`vueData`，现有预构建 UMD 上传仍兼容。

审批类型高代码触发器现在有明确的 main-svc 上下文契约：`userInfo`、`record_old`、`record_new`、
`cclogger`、继承的 `CCService` 查询能力、审批专用键、各挂载节点差异，以及查询实例、工作项、历史实际
处理人和意见的参数化 `cqlQuerySafe` 示例。CLI 新建触发器骨架也带有最终批准注释式最小示例。

系统日志查询使用一级 `systemLog` Domain：`cloudcc get systemLog <projectPath> <info|error> [encodedBodyJson|@file]` 直连 devconsole-svc，只读、仅限当前组织、最近 7 天，横向版失败关闭。详见 `cloudcc doc platform/systemLog devguide`。

关键信息布局使用独立的 `compactLayout` Domain。运行 `cloudcc doc compactLayout devguide` 查看命令、分配约束和 provider 差异。

角色、公用小组和队列的 MSAPI create 可选提交各自文档声明的不超过 20 位根 ID；内部关系 ID 仍由服务端生成。角色完整生命周期、父角色候选、子树移动和用户分配见 `cloudcc doc role devguide`；不要手工提交角色闭包、gap 或 level。

客户与潜在客户公海池设置使用一级 `marketSea` Domain，覆盖池、成员/字段、生成队列镜像、持有上限与开关。MSAPI 要求 MetadataService 1.2.28+；Lightning UIAPI 强制写前读取和写后回读，Horizontal 失败关闭。运行 `cloudcc doc marketSea devguide` 查看完整命令与安全边界。

搜索布局使用前先执行 `cloudcc capabilities searchLayout` 和目标 section 的 `candidates`，完整命令与 JSON 契约见 `cloudcc doc searchLayout devguide`。

选项列表字段新增选项必须先读取已有值、去重后提交、提交后回读核验；已有选项直接复用。详见 `cloudcc doc fields devguide`。

CloudCC CRM/PaaS 离线 Go 技能，发布目标：`MSAPI`。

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

从 `2.2.107` 开始，Windows 全局启动器不再切换或恢复共享控制台代码页；CLI 在控制台使用原生 Unicode 输出，重定向或管道保持 UTF-8，命令结束后输出不会被终端重绘清除。

包内 `tools/bin/cloudcc` 和 `tools\bin\cloudcc.cmd` 也会自动选择平台/架构，可不全局安装而直接运行。全局命令引用当前完整技能目录，正常原地升级后继续可用；移动目录后重新安装。重复安装不会重复增加 PATH，已有非受管同名文件会报错而不会被覆盖。Windows 技能路径不能包含 `%` 或换行。

## 文档查询

`tools/bin/cloudcc doc` 和 `tools/bin/cloudcc doc list` 列出离线模块索引及两类文档命令。
使用 `tools/bin/cloudcc doc <module> introduction` 阅读功能介绍，使用
`tools/bin/cloudcc doc <module> devguide` 阅读命令、参数和示例；省略类型默认读取 devguide。
支持模块短名、资源名/别名及完整路径，例如 `classes`、`objects`、`user`、
`platform/classes`、`methodology/projectGovernance`。查询文档不读取项目配置或访问网络。

## Runtime

```bash
tools/bin/cloudcc --version
tools/bin/cloudcc doctor provider /path/to/project
tools/bin/cloudcc doctor platform /path/to/project
tools/bin/cloudcc create project horizontal-demo --platform horizontal --main-app-url https://tenant.example.com --username user@example.com
tools/bin/cloudcc doc dataIndex
tools/bin/cloudcc plan dataIndex /path/to/project Account --fields ownerId,createdDate
tools/bin/cloudcc create dataIndex /path/to/project Account --fields ownerId,createdDate --confirm --wait
tools/bin/cloudcc analyze dataIndex /path/to/project Account
tools/bin/cloudcc plan-delete dataIndex /path/to/project Account --indexes idxref_xxx --reason "reviewed cleanup"
tools/bin/cloudcc domains
tools/bin/cloudcc domain metadata
tools/bin/cloudcc domain classes
tools/bin/cloudcc doc fieldDependency
tools/bin/cloudcc doc platform/openapi introduction
tools/bin/cloudcc create openapi /path/to/project '{"objectApiName":"Account","data":[{"name":"Example account"}]}'
tools/bin/cloudcc uploadAttachment openapi /path/to/project <recordId> <filePath> '[optionsJson|@file]'
tools/bin/cloudcc submitApproval openapi /path/to/project '{"relatedId":"<recordId>","comments":"请审批"}'
tools/bin/cloudcc doc dataBulk
tools/bin/cloudcc schema dataBulk /path/to/project Account
tools/bin/cloudcc submit dataBulk /path/to/project Account INSERT @accounts.json --format json --wait --output-dir ./bulk-results
tools/bin/cloudcc status dataBulk /path/to/project <jobId>
tools/bin/cloudcc results dataBulk /path/to/project <jobId>
tools/bin/cloudcc format classes ExampleClass /path/to/project --write
tools/bin/cloudcc format highcode /path/to/project --check
```

Strict MetadataService package: low-code operations require MetadataService.

从技能 `2.2.86` 开始，`platformMode` 缺省仍是 Lightning，只有显式 `horizontal` 才进入横纵版。可用 `cloudcc create project <name> --platform horizontal` 生成不含 Lightning 凭据的嵌套配置，Lightning JSON/accessToken 合同保持不变。

从技能 `2.2.88` 开始，横纵版配置 MetadataService 后可由 `auto` 探测或显式 `msapi` 执行共享低代码、`dataIndex` 和 `dataBulk`，常规 OpenAPI query/pageQuery/create/update/delete/upsert 通过 `distributor.action` 执行。从 `2.2.89` 开始，接口注册器 MSAPI 支持完整元数据 CRUD；接口注册器 UIAPI 管理和其他未验证远程通道继续失败关闭。

技能 `2.2.90` 明确限制横纵版低代码 UIAPI 不使用 main-app 历史 `/api/*` Jersey Resource。该接口族长期未维护，不能保证完整性；对象、应用、记录类型、对象视图、页面布局、币种和会计年度等曾验证可达的 Jersey 路由也统一失败关闭，等待独立的 Struts Action 适配。MSAPI、`distributor.action` OpenAPI 和 Lightning 行为不受影响。

同一 `2.2.90` 横纵版兼容功能现已覆盖高代码 Struts 通道：类、触发器、定时类、VisualPage、静态资源和横纵版独有 customComponent。VisualPage/customComponent 有独立离线开发指南和生成约束，不复用 Lightning customPage/pagecomponent 或 devconsole；script、html 和 MCP 不在本阶段范围。写操作按 HTTP 2xx/3xx 报告 `submitted`，不把 main-app JSP 正文当作权威写入回读。

从 `2.2.91` 开始，六个横纵版高代码 domain 会在同一 Action 会话内精确恢复并详情确认 publish ID，然后原子写入各自本地配置；无法确认唯一 ID 时保留 `submitted` 并报告 `idResolution=unresolved`。该补充流程不解析 JSP 业务成功标志，也不改变 Lightning 路由。

从 `2.2.92` 开始，Lightning 接口注册器支持 POST-only SOAP/原始 XML 调试和高代码离线编译。CLI 会在发网前校验 XML 请求并脱敏日志中的 XML 凭据；SOAP 1.1/1.2 的调试文件和 Java 示例见 `cloudcc doc platform/apiRegistrar devguide`。MetadataService CRUD 与横纵版运行态限制不变。

从 `2.2.98` 开始，Lightning 接口注册器 POST JSON 调试支持 `["xxx"]` 等根数组。CLI 在发网前校验字符串类型的 `requestBody` 并保持原文不重排；自定义类、触发器和定时类通过只含字符串键 `"__rawBody"` 的 Map 使用同一契约，现有 `cloudcc.jar` 无需刷新。

从 `2.2.99` 与 MetadataService `1.1.85` 开始，MSAPI `fieldTracking` 对已有候选字段的追踪配置不限制数量，也不读取或校验公有云 `FIELD_TRACK / RES010`；Lightning UIAPI 仍由 setup-service 决定平台侧限制。

从 `2.2.100` 与 MetadataService `1.1.86` 开始，MSAPI `J` 长文本字段显式 `schemefieldLength` 最多为 131072，省略时仍默认 32000，并继续使用 `clob_fieldN`；setup-service/setup-web 保持不变。

从 `2.2.101` 与 MetadataService `1.1.87` 开始，`ccchat` 作为唯一一级 Domain 管理全局设置与对象微贴跟踪。MSAPI 由 MetadataService 审计编排并交给 setup-service 权威执行；Lightning UIAPI 直连既有接口，horizontal UIAPI 失败关闭。数据归档不在本能力范围内。

从 `2.2.104` 与 MetadataService `1.1.88` 开始，MSAPI 存储字段按目标对象实际物理列分配数字序最小的空槽；`J` 与 `A` 共享真实 `clob_fieldN` 池，`J` 不再有固定条数限制。Lightning setup-service/setup-web 的既有限制保持不变。

从 `2.2.108` 与 MetadataService `1.1.91` 开始，公式字段严格执行公开类型契约：返回类型仅 `S/c/D/F/N/P/U/L`；可选末端引用类型仅 `S/U/P/c/N/D/F/L/Q/B/X/E/H/V/IMG/SCORE/MR`；`Y/M` 只用于关系路径。已有公式和累计汇总字段可读取、可在未修改公式定义时原样保留，但不能作为新建或变更公式的操作数。先运行 `cloudcc candidates fields` 查看目标环境候选与排除原因，再按 `cloudcc doc fields devguide` 完成计划和应用。

从 `2.2.109` 与 MetadataService `1.1.92` 开始，`lookupFilter` 支持独立查询、候选、计划式创建/更新/停用/清空/删除，也可把同一友好结构嵌入 `fields.lookupFilter`，与 `Y/M/MR` 关系字段一起创建或更新。完整流程见 `cloudcc doc lookupFilter devguide`。

从 `2.2.110` 与 MetadataService `1.1.93` 开始，删除 `dataIndex` 必须经过 `plan-delete` 预览和独立 `approve-delete` 人工批准。主键和唯一索引禁止删除；其余索引名称和来源仅作为风险标签。计划会返回有界表数据量，超过可配置的默认 1,000,000 行阈值时提示 `CAUTION_LARGE_TABLE`，`tableRowCountExact=false` 表示至少该数量。challenge、fingerprint、approve scope、逐项事件和回读缺一不可，旧 `optimize --confirm` 不再执行删除。

从 `2.2.112` 与 MetadataService `1.1.94` 开始，MSAPI 新建字段会自动补齐并强制校正系统管理员 `aaa000001` 为可见、非只读。重复管理员权限会去重；批量字段项省略权限时继承根级权限；地址和地理位置子字段使用同一规则。普通更新未传权限时不产生权限变更，加密可见权限仍独立配置。

从 `2.2.113` 与 MetadataService `1.1.95` 开始，查找筛选器支持类型化 `startsWith`、`in/notIn`、`isNull/isNotNull`，修正 `m/h` 比较语义，并统一校验友好结构与旧 `conditionVals`。候选接口返回逐字段操作符、排除原因和选项键；完整示例见 `cloudcc doc lookupFilter devguide`。

从 `2.2.93` 开始，字段公式能力按 setup-svc 的实际 SQL 执行链路说明：不再把独立 JavaScript 表达式引擎的函数当成字段公式内建函数；MySQL 原生函数、可选 Oracle 兼容存储函数和 CloudCC 专用函数分别记录。MetadataService `1.1.77` 会生成 MySQL `concat(...)` HYPERLINK，并在计划阶段执行目标数据库只读预检。

从 `2.2.94` 开始，自定义设置新增/修改字段使用 MetadataService `1.1.80` 的局部更新、默认语言标签补齐、严格更新行数检查、布局策略校验和非破坏式布局补齐。使用前先读 `cloudcc doc platform/customSetting devguide`，按 plan/apply/readback 流程执行。

从技能 `2.2.87` 开始，PC 页面布局可在独占单列分组中用 `type=customPage`、`customPageId`、`pageApi` 引用已经存在的自定义页面。布局详情返回相同的可复用结构，布局克隆保留引用，旧 `LIGHTNINGPAGE_` 输入仅作兼容；要求 MetadataService `1.1.75` 或更高版本。运行 `cloudcc doc platform/pagelayout devguide` 查看完整参数、限制、命令和验收方式。

从技能 `2.2.76` 开始，报表和仪表板安全写入要求 MetadataService `1.1.68` 或更高版本，覆盖根更新与聚合替换分流、集合三态、Matrix 两行分组上限、`totalrecord` 闭包、引用保护和完整删除清理。

从技能 `2.2.77` 开始，关系字段完整入库要求 MetadataService `1.1.69` 或更高版本：自动反向相关列表必须传 `childrelationName`，按 setup-svc 的 `custom` 类型和 `aee`/`afa`/`bcb` 标识规则写入，并按自然键安全收敛历史错误类型行。

从技能 `2.2.80` 开始，使用 `tools/bin/cloudcc domains` 查看统一一级 Domain 分类。`dataIndex`、`dataBulk` 是 MSAPI-only Data Extension Domain，要求 MetadataService `1.1.71`；它们由 MetadataService 承载但不属于元数据。`openapi` 是 Integration Domain，继续直接调用 `api-svc`。

从技能 `2.2.85` 开始，Domain 发现采用能力组与叶子资源两层目录：`domain metadata|highcode` 返回子资源，`domain fields|classes` 返回 provider 路由、命令形式和文档；默认查询完全离线，也可用 `domains --format table` 和 `--category` 筛选。

从技能 `2.2.81` 开始，普通业务数据 CRUD 统一使用 `openapi`，标准 CRM 对象和自定义对象都支持。`dataBulk` 仅用于大批量数据导入、初始化和离线批处理，不用于日常业务操作；`dataIndex` 仅用于数据库索引优化；对象、字段、页面、权限和流程等平台二开配置使用对应元数据 Domain。

从技能 `2.2.83` 开始，`openapi` 支持给已有业务记录流式上传并绑定附件，以及把已有业务记录提交到目标租户已配置的批准过程。上传后绑定失败会返回未绑定文件标识且不自动删除；审批返回 `Manual` 时需补有效 `fprId` 重试。两项能力均直连 api-svc。

该包由 `cc-customization-expert-go` 的共享核心生成。低代码能力及 provider 状态见 `capability-matrix.json`；高代码资源继续复用 CloudCC 原 resource/API 通道。

项目交付目录和跨模块长期标准按 `cloudcc doc methodology/projectGovernance devguide` 治理；可用 `tools/bin/cloudcc doctor project-governance <projectPath>` 只读检查标准索引、元数据、AGENTS 读取门禁和流程图入口。通用包不内置任何客户项目标准正文。

项目最终文档、项目专用工具、数据/部署/培训/集成包按 `cloudcc doc methodology/projectOutputs devguide` 治理；`init project-outputs` 只创建根 `outputs/` 的 README、索引和 manifest，具体产出目录按项目要求动态创建，`doctor project-outputs` 只读检查路径、状态、SHA-256 和敏感内容风险。

需求、方案设计和高代码需求都先做平台标准元数据能力匹配。字段、对象、布局、验证规则、查重过滤器、工作流/审批、共享/权限、公式/汇总、自动编号、查找筛选、相关列表等低代码能力能满足时，优先用平台元数据实现；即便用户把事项归类为高代码，也应先说明可用低代码能力，再判断是否需要自定义类、触发器或定时类补充。

端到端测试按 `cloudcc doc methodology/testGovernance devguide` 采用建议层＋人工确认层：`init test-governance` 只创建缺失的中性骨架，`advise testing` 输出非阻断建议，`decide testing` 保存人工范围决定，`record testing` 保存运行 manifest，`doctor test-governance` 只读检查结构、哈希、引用和敏感文件风险。通用包不内置客户测试用例、决策、运行证据或 UAT 结论。

技能包根目录包含 `cloudcc-cli.config.json`。公有云默认使用 `https://dc52.apis.cloudcc.cn/metadata`；私有云初始化时将当前环境的 `metadataService.url` 改为用户提供的私有云 MetadataService 地址。

批量创建对象、字段和全局选项列表时，plan metadata 会返回 `batchItemResults`、`batchExecutableCount` 和 `batchPrecheckFailedCount`。调用方可以在 apply 前区分 `PLANNED`、`SKIPPED`、`FAILED_PRECHECK` 单项结果；实际 apply 仍保持 SQL 批处理和事务保护。

全局对象字段字典按元数据处置决策表治理：优先采用最终设计明确 API，其次结构化 API 列、英文源字段 snake_case 规范化，再用中文拼音兜底；迁移定位键、源编码映射、仅 crosswalk、系统字段和全局选项集必须先分流，不能进入 MSAPI fields plan。

调用方通过 `cloudcc doc platform/classes|triggers|timer devguide` 或 `cloudcc doc platform/almRelease devguide` 认识高代码发布命令；这些文档说明了 classes 本地编译、setup-svc validate、save 的顺序，以及 triggers/timer 远程 validate 后 save、失败返回和源码编码规则。从技能 `2.2.7` 开始，高代码发布建议 setup-svc `19.3.R20` 或更高版本，不要求 MetadataService 版本门槛；setup-svc 分支版本只做提醒，不按字符串直接阻断。

Java 高代码由 CLI 内置 Go 轻量格式器单次整理 4 空格缩进、Tab、LF、行尾空白和安全的同一行普通语句，不启动 JVM，也不携带 formatter JAR。`cloudcc format <classes|trigger|timer> <name> [projectPath] --write` 可显式整理单个资源，`--check` 和 `cloudcc format highcode [projectPath] --check` 只读复核。publish 会尽力整理并写回源码后继续 validate/save；整理异常只报告 `format_warning`，真正的结构、编译和远程验证仍保持严格。

从技能 `2.2.65` 开始，Lightning 仪表板通过 MetadataService `1.1.60` 创建完整聚合：可选的 `lightningdashboard` 文件夹、仪表板根、最多 15 个组件及筛选条件。`get/getList/detail dashboard` 使用专用元数据读取接口，`runtime dashboard` 只读核验目录可见性；`recentDashboard` 为空不代表仪表板不存在。

从技能 `2.2.66` 开始，简档标准创建通过 MetadataService `1.1.61` 从真实回读的来源简档复制；有意创建空白简档必须显式传 `blank=true`。更新只修改目标简档下已有 infoset 的状态，缺失权限不会自动补建，旧 UI 字符串和关系身份变更会在计划阶段被拒绝。

从技能 `2.2.38` 开始，classes/triggers/timer 创建默认按 setup-svc 新版自定义代码语义发送 `version=3`；更新会先读取目标 detail，优先沿用线上记录的 version，线上 version 为空按旧版 `2` 处理，保存后再把线上 ID/version 写回本地 `config.json`。

从技能 `2.2.39` 开始，会计年度和区域层级进入 MetadataService 低代码域：`fiscal-years` 管理年度及下级会计季度，详情返回 `fiscalQuarters[]`，年度 spec 可嵌套 `quarters[]`，并提供 `createQuarter/deleteQuarter fiscalYear` 快捷命令；`areas` 仅按 setup-web `/api/area/queryTree`、`/api/area/saveArea`、`/api/area/DeleteArea` 建模。用户管理 CLI 改用 setup-svc `/api/usermange/*`，删除/disable/deactivate 统一为停用用户。

从技能 `2.2.40` 开始，CloudCC `accessToken` 自动刷新如果在 `/api/cauth/token` 失败，会立即返回接口失败原因并提示检查当前环境的 `cloudcc-cli.config.json` 配置，不再继续请求到只剩通用缺 token 错误。

从技能 `2.2.52` 开始，CLI 对 `/api/cauth/token` 获取的 CloudCC `accessToken` 增加过期前缓存失效、token 错误识别、自动刷新和原请求重试；setup-svc/api-svc、customPage/pagecomponent devconsole envelope、triggers/classes/timer 发布辅助调用、high-code scan 和 MetadataService 401/invalid_token 都会在 token 被拒绝时给出明确刷新结果或配置检查提示。

从技能 `2.2.53` 开始，验证规则 CLI 用户级文档说明 `$User.id`、`$User.name`、角色、简档和联系信息等常用属性，并保留 `$User.<schemefieldName>` 动态用户对象字段能力。

从技能 `2.2.54` 开始，页面布局 CLI/MSAPI 支持 setup-web 详情页的全部布局能力：PC 页面布局、移动页面布局、行式布局、悬停布局和动态页面布局规则；动态布局支持规则、主条件、二级条件、触发动作、启停和删除计划，要求 MetadataService `1.1.54` 或更高版本。

从技能 `2.2.55` 开始，`cloudcc --help` 明确展示用户管理的完整 setup-svc 直连动作，包括查询列表、视图、新增/编辑表单、详情、创建、更新、停用、重置密码、解锁、解绑 MFA 和发送邮件；命令级回归测试同步覆盖这些 `/api/usermange/*` 路由和请求体包装。

从技能 `2.2.56` 开始，菜单创建未传简档或应用选择时默认展开当前租户全部 `tp_sys_profile` 和 `tp_sys_app`：全部简档写入启用的菜单可见性且 setup-svc `tabState=show`，全部应用写入 `tp_sys_app_tab`；显式简档状态按 setup-svc 三态字符串 `show`、`hidden`、`close` 传入；只有显式传入简档或应用集合时才限制到指定范围，要求 MetadataService `1.1.55` 或更高版本。

字段创建通常省略 `id`，由 MetadataService 生成 setup-svc 兼容 ID；显式自定义字段 ID 必须匹配 `^ffe[A-Za-z0-9]{17}$`。历史错误前缀、长度、下划线或非法字符使用 `cloudcc audit fields` 只读检查，再用 `cloudcc repair fields` 生成 `repair-id` 计划并显式 apply；禁止脚本直接更新租户元数据表。严格校验和修复要求 MetadataService `1.1.73` 或更高版本。

从技能 `2.2.58` 开始，按钮 CLI 用户级文档以 MetadataService JSON spec 作为创建入口；自定义按钮 `event` 对齐 setup-web/setup-svc 的四种类型：`lightning`（界面显示 `template`）、`lightning-script`、`lightning-url`、`URL`（界面显示 `url`）。单个按钮创建和 `buttons[]` 批量创建使用同一套字段；`URL` 按钮使用 `url` 填写跳转地址并由 MetadataService 同步写入 `url` 与 `functionCode`。该能力要求 MetadataService `1.1.57` 或更高版本。

从技能 `2.2.59` 开始，高代码创建入口兼容实际使用习惯：`cloudcc create trigger|triggers <encodedJson|@file>` 在项目根执行时会使用当前目录作为项目路径并保存触发器元数据，不再把编码 JSON 当目录名；未传 `triggerSource` 时自动补一行无业务逻辑注释，避免 setup-svc 对空源码抛出异常；`cloudcc create plugin|plugins <name>` 作为 `pagecomponent` 兼容别名，并把驼峰/下划线名称规范化为小写连字符组件目录。

从技能 `2.2.60` 开始，高代码发布严格优先使用当前 `id`；仅当 `id` 缺失或为空时才兼容旧包的 `devid` / `devId`，三者都不存在时才按新增处理，避免旧触发器、类或定时类被误判为新增并触发 API 名唯一键冲突。

从技能 `2.2.61` 开始，高代码 Java 资源遵守一个文件一个顶级资源类。自定义类必须且只能声明与资源同名的 `public class`；第二个包级类型、触发器/定时类 SOURCE 中的命名局部类型会在远程请求前被阻断。生成代码时，同一职责优先拆为私有方法，独立或可复用职责通过 `cloudcc create classes` 创建单独资源；小型 `private static` 嵌套数据载体仅作为例外并产生本地校验提示。

从技能 `2.2.72` 开始，`cloudcc create trigger <objectApi/TriggerName>` 是主用方式，使用 `backend/triggers/<objectApi>/<TriggerName>` 目录，生成继承 `CCTrigger` 的正确本地骨架，并把对象 API Name 写入 `config.json.schemetableName`；扁平 `<TriggerName>` 继续兼容。SOURCE 标记只包构造函数里的可执行片段，触发器仍以真实 `targetObjectId` 和 `triggerTime` 确定对象与时机，定时类则由 `scheduleJob.prgid` 绑定运行，不属于业务对象。
从技能 `2.2.73` 开始，触发器和定时类本地骨架提供与平台一致的 `userInfo`/`cclogger` 日志上下文。

业务数据批量作业使用一级 `dataBulk` Domain。UIAPI 包不可执行，Universal 只有选择 MSAPI provider 时可执行。

## 业务数据 Bulk API

普通业务记录 CRUD 使用 `openapi`。`cloudcc schema dataBulk <projectPath> <object>` 先查询可写字段、示例、自动编号状态和 `maxInlineRecords`；`cloudcc submit dataBulk <projectPath> <object> <operation> <recordsJson|@file> [--format json|ndjson|csv] [--external-key-field <apiName>] [--chunk-size <n>] [--wait] [--output-dir <dir>]` 仅用于大批量数据导入、初始化和离线批处理；使用 `status/results/resume/retry/cancel dataBulk` 管理作业。

Bulk API 按 MetadataService 的对象/字段到物理表映射直接写业务表，不走 MetadataService plan/apply，不执行验证规则、触发器、查重过滤器、共享规则或工作流。系统字段、逻辑删除字段、owner/create/modify 字段和自动编号由服务端管理。

服务端默认关闭 Bulk API，必须显式配置 `MDS_BUSINESS_DATA_BULK_ENABLED=true`。使用 CloudCC accessToken 时，默认 scope 需要在保留 `metadata:read,metadata:plan` 的基础上追加 `data:bulk:read,data:bulk:write`；执行 `DELETE_BY_ID` 还需要 `data:bulk:delete`。

直接调用 MetadataService 时，先用 `GET /metadata/v1/data/objects/{selector}/write-schema` 查询可写字段；用 `POST /metadata/v1/data/bulk/jobs` 提交 JSON job，例如 `{"object":"Account","operation":"INSERT","records":[{"name":"A"}]}`；NDJSON 使用 `POST /metadata/v1/data/bulk/jobs/ndjson?object=Account&operation=INSERT` 和 `application/x-ndjson`；CSV 使用 `POST /metadata/v1/data/bulk/jobs/csv?object=Account&operation=INSERT` 和 `text/csv`；状态、结果和控制接口分别是 `GET /metadata/v1/data/bulk/jobs/{jobId}`、`GET /metadata/v1/data/bulk/jobs/{jobId}/results`、`POST /metadata/v1/data/bulk/jobs/{jobId}:resume|:retryFailed|:cancel`。CloudCC accessToken 通过 `accessToken` header 或 `Authorization: Bearer <token>` 传入。

默认单次 inline 记录数受 MetadataService `MDS_BUSINESS_DATA_BULK_MAX_INLINE_RECORDS` 限制，默认 200。服务端使用 `MDS_BUSINESS_DATA_BULK_BATCH_SIZE` 控制 job 内批量写入大小，使用 `MDS_BUSINESS_DATA_BULK_WORKER_CONCURRENCY` 控制同一服务实例的 Bulk worker 并发；大批量 `INSERT` 必须走服务端批量 DML，而不是逐行事务。CLI 会读取 `write-schema.maxInlineRecords`，超过限制或传入 `--chunk-size` 时自动分片提交多个 job 并等待结束；`--output-dir` 生成 summary/success/failed JSON 文件，终端只输出聚合摘要。直接调用 MetadataService 时由调用方按 `maxInlineRecords` 自行分片；超限会返回 `bulk_inline_limit_exceeded`。

从技能 `2.2.41` 开始，`cloudcc get/getList view` 统一作为对象视图列表查询，可传对象 ID/API 名/前缀或 JSON filter；`detail/editInfo view` 才按 viewId 查详情。字段文档明确 `P`、`c`、`N`、`LT` 的 create/update/upsert 精度规则为 `length + decimalPlaces <= 18`，历史非法字段需要先修复字段定义，CLI 不自动缩短字段。

创建页面布局不传源布局和内容时会根据对象元数据自动生成字段分区、详情页按钮和真实入向关系相关列表，基础短字段优先进入双列 `基本信息` 并均衡排布。`contentMode=auto|explicit|clone|blank` 控制自动设计、手工内容、精确复制和真正空白；显式空数组禁止该类别自动补齐。创建/复制默认不分配；显式 `--assign` 后，重复的 `--profile` 与 `--record-type` 按笛卡尔积展开，省略简档表示全部简档，省略记录类型表示主类型，`--include-main-record-type` 可额外加入主类型。已有布局仍使用独立的 `assign pagelayout`。该能力要求 MetadataService `1.1.74` 或更高版本。

从技能 `2.2.43` 开始，币种管理进入 MetadataService 低代码域：`currencies` 支持币种列表、详情、可新增币种、高级汇率读取，固定币种新增/修改/启停/汇率维护，高级多币种开关，dated rate 新增/修改/删除，以及要求显式重算 `rates[]` 的公司本位币变更计划。

从技能 `2.2.44` 开始，验证规则 CLI 用户级文档按 setup-service `validateFunction` 实际函数补充运算符和函数说明，示例使用服务端实际存在的 `ISNULL`，不把 `ISBLANK` 或前端面板中未确认的 `PRECISE*` 函数作为验证规则能力承诺。

从技能 `2.2.75` 开始，验证规则创建、计划和显式校验会在提交计划前读取目标字段及动态 `$User.<schemefieldName>` 用户字段，并使用技能包内置 cceg 编译表达式；失败时不创建计划。`platform/validationRule` 用户文档只描述 CLI 能力和使用方法，不再暴露内部实现说明。

从技能 `2.2.47` 开始，公式字段创建要求 MetadataService `1.1.51` 或更高版本：调用方只传 `formulaText` / `formulaType`，MetadataService 按目标对象字段元数据生成 `executeExpression`，自动派生跨对象公式依赖写入 `tp_sys_relevance`，并在缺对象、缺字段、缺 `$User` 字段或关系字段缺 lookup 目标时于计划阶段返回明确原因。

从技能 `2.2.51` 开始，接口注册器运行态 `debug`、`logs`、`logDetail` 的 CLI 输出会在展示前脱敏常见 Token、Authorization、Cookie、Secret、Password、API Key 等敏感值，包括字符串形式请求/响应体中的常见鉴权片段。

从技能 `2.2.50` 开始，记录类型详情的选项列表值分配纳入 MetadataService：`saveDependency/assignPicklistValues recordType` 生成 `record-types save-dependency` 计划，对齐 setup-svc `/api/recordType/saveDependency` 的所选值全量替换、未选旧值删除和默认值设置语义，要求 MetadataService `1.1.52` 或更高版本。

CloudCC 高代码主动调用外部 HTTP 服务时，先读取 `cloudcc doc platform/apiRegistrar devguide`。接口注册器的配置 CRUD 属于 MetadataService 域；Lightning 的调试和日志属于 setup-svc 实时运行态，横纵版不开放 `debug/logs/logDetail`；业务源码只引用调试成功且为 `ACTIVE` 的 `apiCode`。从技能 `2.2.33` 开始，接口注册器运行态调试/日志和高代码远程调用调整要求 MetadataService `1.1.41` 或更高版本，并建议 setup-svc `19.7.R8` 或更高版本。

## Package Purity

本包是生成产物，不包含 `.git`、`.claw`、测试夹具、项目证据、凭据或本地绝对路径。请勿直接修改 `dist/`；修改源代码或模板后使用仓库发布脚本重新生成。

## 项目目录治理

`cloudcc doc projectLayout devguide` 提供完整目录树、逐目录职责、必需/阶段/按需/本地创建条件、内容归属及初始化与检查能力边界。`doctor project-layout [projectPath]` 离线检查目录、Git 跟踪/暂存、交付入口及归属；`init project-layout [projectPath]` 只创建不覆盖的可选目录登记。客户端脚本的唯一源码路径为 `frontend/scripts/<objectApi>/<name>/`；创建、发布、扫描使用同一标准，支持显式 projectPath，已有资源不覆盖。
