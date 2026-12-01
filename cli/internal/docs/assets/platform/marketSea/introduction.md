# CloudCC 公海池设置 CLI

`marketSea` 管理客户（Account）与潜在客户（Lead）的公海池设置，包括池规则、管理员与成员、两套展示字段、
默认/用户特殊持有上限和对象级启停开关。它不执行领取、退回、转移或自动回收等运行时业务操作。

常用读取命令：

```bash
cloudcc capabilities marketSea . Account
cloudcc get marketSea . Account
cloudcc detail marketSea . Lead 华东潜客公海池
cloudcc candidates marketSea . Lead users 张三
cloudcc limits marketSea . Account
cloudcc switch marketSea . Lead
cloudcc impact marketSea . Account 华东客户池 delete
cloudcc audit marketSea . Account
```

MSAPI 写命令只生成 plan，审阅后必须显式 apply；Lightning UIAPI 直接调用标准 setup-service，并执行写前读取、
自然键防重和写后回读，但没有 MetadataService 台账或精确回滚。Horizontal UIAPI 没有经验证的维护中 Struts
合同，返回 `market_sea_horizontal_uiapi_unsupported`，不得回退到历史 Jersey `/api/*`。

完整 JSON、Provider 差异、限制配置、开关副作用和排障说明：

```bash
cloudcc doc marketSea devguide
```
