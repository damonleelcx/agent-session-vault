# 凭证黑名单（T-0.5 草案）

验收 T8.1.x 还没有做：没有测试机，不能放正控标记串再做 Procmon。本文件只登记**路径规则**。评审签字：未签。T-0.5 不勾。

采集器在每次 `open` 前必须拒绝下列路径。命中即错误，不读内容。

## 全局规则（文件名或路径片段，大小写不敏感）

- `*credentials*`
- `auth.json`
- `*.key`（Claude Code 的 `sessions/<pid>.<hash>.key` 落在这条里）
- `*token*`（只匹配路径，不匹配普通单词 `tokens.d.ts` 这类文档时要靠「凭证目录优先」；实现时用路径后缀和文件名，不用正文搜索）
- `Local State`
- `Cookies`
- `Network Persistent State`
- `keychain` / `钥匙串`
- `secrets.*`
- 键前缀 `secret://`（SQLite，不是路径）

## 逐工具（本次在 Windows 日常机上见到的具体路径）

| 工具 | 黑名单路径 | 证据 |
| -- | -- | -- |
| Claude Code | `%USERPROFILE%\.claude\sessions\*.key` | 目录列表见到多个 `*.key`，每个 119 字节。内容未读 |
| Codex | `%USERPROFILE%\.codex\auth.json`、`auth.json.lock`、`auth.lock` | 文件存在。内容未读 |
| Cursor | `ItemTable` 里 `secret://` 前缀的键 | 只读 `immutable=1` 查询，`ItemTable` 有 17 行，`cursorDiskKV` 有 0 行。值未读 |
| DeepSeek Harness | `%APPDATA%\@deepseek-ai\dsh-desktop\Local State`、`Network\Cookies`、`Network Persistent State`，以及 `Partitions\*\` 下同名文件 | 只登记文件名。内容未读 |
| 其余 17 个工具 | 本机未安装，没有实测到专有凭证路径 | 仍套用全局规则。未安装不等于没有凭证文件 |

## 明确不放进黑名单、只当账号线索的位置

这些文件能标账号，但不是登录凭证。实现时只取标识并立刻哈希，不入库明文，也不把哈希的原文写进日志。

| 工具 | 位置 | 本次看到的形态 |
| -- | -- | -- |
| Claude Code | `%USERPROFILE%\.claude\.claude.json` 的 `userID`、`machineID` | 两个标量都是 64 字符字符串。值未写入本仓库 |
| Codex | 会话 JSONL 首行 `session_meta` 的 `payload.creator_account_id` / `payload.creator_user_id` | 键在结构抽样里出现。值未提取 |
| Codex | `%USERPROFILE%\.codex\installation_id` | 36 字节文件。内容未读。它更像安装号，不能单独当账号 |
| Cursor | `cursorDiskKV` 里带 `google-oauth2` 的键名 | 键名后缀像账号 id。未写入本仓库 |
