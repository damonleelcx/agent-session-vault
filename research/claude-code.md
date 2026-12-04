# Claude Code（T-0.2.1）

日期：2026-12-03。只读。没有打开 `sessions\*.key`。

## 安装形态

- 编码会话在 CLI / 桌面应用写出的 JSONL 里。桌面包装在 `%LOCALAPPDATA%\ClaudeApp\Claude_6.28899.6.0_x64__pzs8sxrjxfjjc\app\claude.exe`，产品版本 **6.28899.6**。
- `where claude` 找不到独立 CLI。会话文件里的 `version` 字段是 **2.1.330 / 2.1.326 / 2.1.317**，这是会话格式指纹，和桌面外壳版本不是同一个数。

## 会话存储

- 根：`%USERPROFILE%\.claude`
- 会话：`.claude\projects\<编码后的 cwd>\*.jsonl`
- 同目录还有 `backups`、`cache`、`file-history`、`plugins`、`recovered-sessions`、`scheduled-tasks`、`session-env`、`sessions`、`shell-snapshots`、`telemetry`
- 根上没有 `history.jsonl`。按技术方案，那个文件即使出现也只是提示词历史，不当会话
- 格式：UTF-8 JSONL，一行一个 JSON。抽样与全量计数都解析得开，**不是加密**
- 换行：390 个文件里 **0 个含 CRLF**。原文按 LF 存
- 部分项目目录路径超过 Windows 传统 260 字符，不用 `\\?\` 前缀时 `Get-ChildItem` 会报找不到路径。实现必须走长路径

## 本机目录名编码（仅 Windows）

看到的对应关系：

| cwd | 目录名 |
| -- | -- |
| `D:\repos` | `D--repos` |
| `D:\repos\roadmap` | `D--repos-roadmap` |
| `D:\repos\Law-Med-agent` | `D--repos-Law-Med-agent` |

和「把每个非 `[A-Za-z0-9]` 字符换成 `-`」一致。macOS / Linux 没有夹具，**不能把这条写成三平台规则**。见 `claude-path-encoding.md`。

## 行类型（390 个文件、268239 行，正则计 `type`）

出现次数靠前的：`message` 71124、`user` 43057、`api-request` 37083、`data-flow-records` 31827、`api-request-blob` 20719、`queue-operation` 9121、`custom-title` 5084、`system` 2145。

- `isSidechain: true` 的行：91643。子 Agent 在这套版本里是有的
- `type=summary`：**0**。标题走 `custom-title`（5084 行）。解析器要把 `summary` 当可选，不能当必填
- 含中文（文件前 20KB 里有 CJK）的文件：抽样阶段 8 个里就能看到；全库前 20KB 扫描是 359/390。中文会话是常态，不是边角

结构抽样（只记键名）里用户行有：`sessionId`、`timestamp`、`type`、`cwd`、`uuid`、`parentUuid`、`isSidechain`、`version`、`message.role`、`message.content[].type`、`message.content[].text`。

## 版本指纹

会话行里的 `version`：2.1.330（153004 次）、2.1.326（18860）、2.1.317（617）。写入式恢复只能认往返通过的指纹。这三份都还没有往返测试。

## 账号标识（非凭证）

`%USERPROFILE%\.claude\.claude.json` 的 `userID`（64 字符）和 `machineID`（64 字符）。值没有写入本仓库。读不到时用目录名。

## 凭证

`%USERPROFILE%\.claude\sessions\*.key`。见 `denylist.md`。

## 样本会话数

- 磁盘上的 `projects\**\*.jsonl`：**390**
- **工具 UI 没有人工点过。** 390 是文件数，不是 UI 里的会话数。不能拿它当测试期望值

## 三平台

| Windows | macOS | Linux |
| -- | -- | -- |
| 已测路径与格式（本行） | 未测。工具有 macOS 版，这是缺口 | 未测。工具有 Linux 版，这是缺口 |

## 结论

- 读取：Windows 上是 **A**（本地 JSONL，格式可解析，未加密）
- 恢复：目标是 **R1**，但版本门没有往返报告，当前不得开放写入。未测平台不写「支持」
