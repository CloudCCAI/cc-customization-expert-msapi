# High-code 能力发现与执行指南

先使用 `cloudcc domain highcode` 查看子资源，再使用 `cloudcc domain <resource>` 获取准确命令：

```bash
cloudcc domain classes
cloudcc domain trigger
cloudcc domain timer
```

编写 Java 高代码前，先查询真实编译包可见能力；叶子 Domain 的 `commands` 也会返回同一前置命令：

```bash
cloudcc capabilities highcode <projectPath> --resource classes
cloudcc capabilities highcode <projectPath> --resource triggers
cloudcc capabilities highcode <projectPath> --resource timer
cloudcc capabilities highcode <projectPath> excel --resource classes
```

`classes` 提交完整顶级类并允许显式 import；`triggers` 和 `timer` 提交由平台模板包装的方法体片段，不能在
SOURCE 中写 import。命令结果来自技能内经过完整性校验的 cceg 编译包，不是目标服务实时扫描；发布前仍以
远程 validate 为准。查看目录不要求 JDK 21；真正执行 classes 本地编译时仍必须满足 JDK 21 门禁。

能力组的动作是子资源动作并集。不同资源的创建、校验、发布、查询和删除命令并不完全相同，
不得根据聚合 `actions` 猜测命令。以叶子资源返回的 `commands` 和对应 devguide 为准。

Lightning 的 `classes` 发布执行本地编译、目标 setup-svc validate 和 save；触发器与定时类执行目标
validate 后 save；页面组件和自定义页面使用 devconsole 边界。横纵版没有 setup-svc/devconsole 高代码通道：
类、触发器、定时类由 CLI 完成本地结构检查（类额外执行本地编译），再提交 main-app Struts Action，
写入结果只按 HTTP 2xx/3xx 判断为 `submitted`，不把页面响应或自动回读作为成功门禁。sidecar 运行在平台外部。
