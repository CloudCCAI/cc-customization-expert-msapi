# systemLog 完整使用指南

`systemLog` 是 CloudCC Skill 的一级 Domain，用于只读查询当前组织的系统日志。底层调用 devconsole 服务的 `/log/pc/systemInfoLog` 与 `/log/pc/systemErrorLog` 两个接口。

## 1. 命令形式

```bash
cloudcc get systemLog <projectPath> <info|error> [encodedBodyJson|@file]
```

- `projectPath` 指定项目目录，读取该目录下的 `cloudcc-cli.config.json` 或 `.cloudcc-cache.json`。
- `info` 查询系统 Info 日志，`error` 查询系统错误日志。
- 第三个参数是可选的请求体 JSON，可直接内联、URI 编码，或用 `@file` 指向 JSON 文件。省略时服务端使用默认分页。

`projectPath` 可以省略：当第一个参数本身就是 `info` 或 `error` 时，CLI 使用当前工作目录。

```bash
cloudcc get systemLog /path/to/project info
cloudcc get systemLog /path/to/project error '{"pageNo":1,"pageSize":20}'
cloudcc get systemLog /path/to/project error @condition.json
cloudcc get systemLog info
```

## 2. 请求体结构

请求体直接对应 devconsole envelope 的 `body`，支持三个字段：

| 字段 | 类型 | 说明 |
|---|---|---|
| `pageNo` | number | 页码，默认 `1` |
| `pageSize` | number | 每页条数，默认 `20` |
| `condition` | object | 过滤条件 |

### condition 字段

两个日志源共有的过滤字段：

| 字段 | 说明 |
|---|---|
| `keyword` | 关键字，匹配日志正文（`infoMessage` / `errorMessage`） |
| `username` | 用户名精确匹配 |
| `requestId` | 请求 ID 精确匹配 |
| `dateStart` / `dateEnd` | 时间范围，格式 `yyyy-MM-dd HH:mm:ss`，两者需要同时提供才生效 |
| `recordType` | 记录类型，`all` 表示不限 |
| `serviceName` | 服务名精确匹配 |

`error` 额外支持：

| 字段 | 说明 |
|---|---|
| `logType` | 日志分类，`all` 表示不限 |

`info` 额外支持：

| 字段 | 说明 |
|---|---|
| `infoType` | 日志类型，`all` 表示不限 |
| `busiType` | 业务类型 |

### 示例

按关键字与时间范围查询错误日志：

```bash
cloudcc get systemLog /path/to/project error '{
  "pageNo": 1,
  "pageSize": 50,
  "condition": {
    "keyword": "timeout",
    "dateStart": "2026-11-29 00:00:00",
    "dateEnd": "2026-11-30 00:00:00"
  }
}'
```

按请求 ID 精确查询：

```bash
cloudcc get systemLog /path/to/project error '{"condition":{"requestId":"abc123"}}'
```

## 3. 平台约束（重要）

### 3.1 组织隔离由服务端决定

`orgId` 由服务端从 `head.accessToken` 解析，调用方无法通过 `condition.orgId` 切换组织。CLI 也不能查询其他组织日志。

### 3.2 时间窗口最多 7 天

服务端会把查询区间裁剪到最近 7 天内：

- 未传 `dateStart` / `dateEnd` 时，默认查询最近 7 天。
- 传入的 `dateStart` 早于 7 天前会被提升到 7 天前。
- 传入的 `dateEnd` 晚于当前时间会被截断到当前时间。

因此传入更早的日期不会报错，但也不会返回更早的数据。

### 3.3 Info 日志最多返回 200 条

`info` 日志在服务端有一个内存保护：当查询未按 `orgId` 过滤时，最多取 200 条记录再分页。由于 `orgId` 只来自 token、不在 `condition` 中，这个上限实际上总会生效。

需要更完整结果时，请缩小时间范围或增加关键字/用户/请求 ID 过滤，而不是增大 `pageSize`。

### 3.4 时间范围过大时的服务端错误

如果查询数据量过大，服务端可能返回：

```text
returnCode: 500
returnInfo: 查询数据量太大，请缩小时间范围。
```

CLI 会把该 `returnInfo` 连同原始 `responseBody` 一起报出，请据此缩小时间范围。

### 3.5 horizontal 平台不支持

`platformMode=horizontal` 的项目不会调用 devconsole 服务，命令直接失败关闭，不会回退到 Lightning 地址。

## 4. 响应结构

成功时输出 devconsole `ServiceResult` 的原始 JSON：

```json
{
  "returnCode": "20-000-OK",
  "returnInfo": "操作成功",
  "result": true,
  "data": {
    "pageNo": 1,
    "pageSize": 20,
    "total": 3,
    "list": []
  }
}
```

成功码是 `20-000-OK`，不是 `200` 或 `000-000`。CLI 同时参考 `returnCode` 和 `result` 判断成功，失败时会附加 `responseBody=<json>` 便于排查。

## 5. 地址与鉴权

接口地址遵循标准 devconsole 拼接方式：

```text
baseUrl + devSvcDispatch(默认 /devconsole) + /log/pc/systemInfoLog
baseUrl + devSvcDispatch(默认 /devconsole) + /log/pc/systemErrorLog
```

`accessToken` 放在 envelope 的 `head` 中，而不是 HTTP 头。若 token 被拒绝，CLI 会自动刷新并通过 `/api/cauth/token` 重试一次；显式设置了 `CLOUDCC_ACCESS_TOKEN` 时不自动刷新。

## 6. 故障排查

| 现象 | 原因 | 处理 |
|---|---|---|
| `systemLog kind must be info or error` | 第二个参数不是 `info`/`error` | 改为 `info` 或 `error` |
| `returnInfo: 查询数据量太大，请缩小时间范围。` | 时间范围过大 | 缩小 `dateStart`/`dateEnd`，或加关键字 |
| 查不到 7 天前的日志 | 服务端 7 天窗口限制 | 属于平台约束，无法绕过 |
| info 日志条数被截断在 200 | 内存保护上限 | 缩小时间范围或增加过滤条件 |
| horizontal 直接失败 | 横纵版无 devconsole | 改用 Lightning 项目 |
| `accessToken必填` | 未配置或 token 失效 | 检查 `cloudcc-cli.config.json`，或运行 `doctor provider` |

## 7. 相关命令

```bash
cloudcc doc platform/systemLog introduction
cloudcc doc platform/systemLog devguide
cloudcc domains --category observability
cloudcc domain systemLog
cloudcc doctor provider
```
