# Codex（T-0.2.2）

日期：2026-12-03。只读。`auth.json` 内容未读。

## 安装形态

- CLI。二进制在 `%LOCALAPPDATA%\OpenAI\Codex\bin\<hash>\codex.exe`（本次看到 `9e1da79431da526b`）。文件版本资源是空的
- 会话行里的 `cli_version` 才是格式指纹
- `where codex` 找不到。说明它不在 PATH 上，但数据目录在用

## 会话存储

- 根：`%USERPROFILE%\.codex`（即默认 `CODEX_HOME`）
- 会话：`.codex\sessions\YYYY\MM\DD\rollout-<本地时间戳>-<id>.jsonl`
- 还看到带下划线的第二段 id：`rollout-<时间>-<id>_<另一id>.jsonl`，和主文件放在同一天目录里。当作独立文件计数，不合并
- 本次目录：`2026\11\19` 2 个文件，`2026\11\24` 31 个文件
- 格式：UTF-8 JSONL。33 个文件、19076 行都有 `type`。**不是加密**。CRLF 文件数 0
- 同根下还有 SQLite（`state_5.sqlite`、`logs_2.sqlite`、`thread_history_1.sqlite`、`goals_1.sqlite`、`memories_1.sqlite`、`queue_1.sqlite`）。本次没有打开这些库。会话正文的权威来源按文件布局是 JSONL，不是这些库。采集器默认不要扫它们，避免把日志和记忆当成会话，也避免碰到凭证

## 行类型

`event_msg` 10304、`response_item` 8724、`session_meta` 33、`token_usage_record` 11、`world_state` 2、`turn_context` 2。

每个文件都有 `session_meta`（33 文件 / 33 次）。首行结构抽样的键：`payload.session_id`、`payload.thread_id`、`payload.cwd`、`payload.cli_version`、`payload.model_provider`、`payload.timestamp`。

16/33 个文件前部含中文。没有 `isSidechain`。

## 版本指纹

`cli_version`：`0.171.0-alpha.13.2`（31 次）、`0.169.0-alpha.11.1`（2 次）。两份都没有往返测试。

## 账号标识（非凭证）

会话 `session_meta.payload.creator_account_id` 与 `creator_user_id`。键出现过，值未提取。`installation_id` 是 36 字节的安装号，不当账号。

## 凭证

`%USERPROFILE%\.codex\auth.json`。见 `denylist.md`。

## 样本会话数

- 磁盘 JSONL：**33**
- **工具 UI 没有人工点过。** 不能当期望值

## 三平台

| Windows | macOS | Linux |
| -- | -- | -- |
| 已测 | 未测（有 macOS 版，是缺口） | 未测（有 Linux 版，是缺口） |

## 结论

- 读取：Windows 上 CLI 会话是 **A**
- Cloud 形态本次没有测到，保持 PRD 起步假设 **C**，不写「支持」
- 恢复：目标 **R1**，版本门未过，不得开放写入
