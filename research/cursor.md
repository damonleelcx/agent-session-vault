# Cursor（T-0.2.3）

日期：2026-12-03。SQLite 用 `file:...?immutable=1&mode=ro` 打开，只查表名、列名、行数和键前缀。没有读值。

## 安装形态

- IDE，VS Code 系。`%LOCALAPPDATA%\Programs\cursor\resources\app\package.json` 的 `version` 是 **3.33.17**
- 同机还有备份目录 `cursor-backups\3.32.4`，说明上一版装过。没有为 3.32.4 单独打开数据库
- CLI 包装在 Cursor 自己的 `cursor.cmd` / `code.cmd`。`%USERPROFILE%\.cursor` 是 CLI / 项目元数据（`cli-config.json`、`projects`），**会话正文不在这里**

## 会话存储

- `%APPDATA%\Cursor\User\globalStorage\state.vscdb`，约 1.48 GB（1554186240 字节）
- 表：`ItemTable`（464 行）、`cursorDiskKV`（105568 行）、`composerHeaders`（71 行）、`remoteAgentHeaders`（0 行）
- `cursorDiskKV` 键前缀（`key` 的冒号前一段，含冒号）：

  | 前缀 | 行数 |
  | -- | -- |
  | `agentKv:` | 78614 |
  | `bubbleId:` | 23168 |
  | `ofsContent:` | 757 |
  | `checkpointId:` | 448 |
  | `composerConvHeaders:` | 118 |
  | `composerData:` | 86 |

- `composerHeaders` 列：`composerId`、`workspaceId`、`createdAt`、`lastUpdatedAt`、`isArchived`、`isSubagent`、`recency`、`checkpointAt`、`subagentTypeName`、`value`
- 工作区库：`workspaceStorage\<id>\state.vscdb` 还有 8 个，体积从 4 KB 到 128 KB。这是旧一代 `ItemTable` 所在的位置。本次没有逐个打开
- 格式：SQLite。库能被只读打开并读出键名，**整库不是加密的**。`ItemTable` 里另有 `secret://` 键，那些键的值不能读

## 版本指纹

应用版本 3.33.17。格式指纹用库里实际出现的表和键前缀，而不是只看应用版本。3.32.4 的库没有打开，不能声称两代都实测过。

## 账号标识（非凭证）

`cursorDiskKV` 有一条键，前缀路径里带 `google-oauth2` 和一个 user id。键名本身含账号标识。原文没有写入本仓库。读不到时用 `Cursor` 这个目录名。

## 凭证

- `ItemTable` 的 `secret://`：**17 行**。`cursorDiskKV` 的 `secret://`：0 行
- 采集只允许白名单键：`composerData:`、`bubbleId:`、`composerHeaders` 表、`checkpointId:`、`composerConvHeaders:`。`agentKv:` 是否含会话正文本次没有读值，**先不当会话源，也不要全表导出**

## 样本会话数

- `composerHeaders` 71 行，其中 `isSubagent=1` 10 行，`isArchived=1` 10 行
- `composerData:` 键 86 个，和表行数不一致。以哪个为准必须等 UI 人工计数，不能用这两个数互相证明
- **工具 UI 没有人工点过**

## 三平台

| Windows | macOS | Linux |
| -- | -- | -- |
| 已测 3.33.17 的 globalStorage | 未测（有 macOS 版，是缺口） | 未测（有 Linux 版，是缺口） |

## 结论

- 读取：Windows 上 **A**（SQLite，`cursorDiskKV` + `composerHeaders`；工作区 `ItemTable` 仍要读，但本次只确认文件在）
- 恢复：写入没做。初判见 `q3-q4.md`。在往返通过前保持 **R3**，不开放 R2
