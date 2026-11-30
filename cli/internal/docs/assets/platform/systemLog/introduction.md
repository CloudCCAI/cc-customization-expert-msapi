# systemLog：系统日志与系统错误日志查询

`systemLog` 是 CloudCC Skill 的一级 Domain，用于查询当前组织的系统 Info 日志和系统错误日志。日志由 devconsole 服务 (`devconsole-svc`) 从 Mongo `cclog` 库读取，属于运行时可观测能力。

它不属于 high-code，也不属于 low-code，也不属于元数据 Domain：它不创建、不修改任何平台配置或业务数据，只做只读查询。

## 能力边界

- 只读：仅提供 `get` 动作，没有写入、删除或生命周期操作。
- 组织隔离：只能查询当前 `accessToken` 所属组织（`orgId` 由服务端从 token 解析，不接受调用方传入）。
- 平台限定：仅 Lightning 可用；`platformMode=horizontal` 不调用 devconsole 服务，直接失败关闭。
- 包可用性：`msapi`、`uiapi`、`universal` 三种发行包都走同一个 devconsole 接口，不做 provider 选择。

## 两个日志源

| 类型参数 | 接口路径 | 说明 |
|---|---|---|
| `info` | `/log/pc/systemInfoLog` | 系统 Info 日志 |
| `error` | `/log/pc/systemErrorLog` | 系统错误日志 |

## 快速开始

```bash
cloudcc doc platform/systemLog devguide
cloudcc get systemLog <projectPath> info
cloudcc get systemLog <projectPath> error '{"condition":{"keyword":"timeout"}}'
cloudcc domain systemLog
```

## 相关命令

```bash
cloudcc domains --category observability
cloudcc domain systemLog
cloudcc doc platform/systemLog introduction
cloudcc doc platform/systemLog devguide
```
