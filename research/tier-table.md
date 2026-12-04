# 档位表（T-0.3 草案，尚未回写 PRD）

日期：2026-12-03。这是实测草稿。PRD §4.1 还没改，所以 T-0.3 不勾。

读档只有在 **这台 Windows 日常机上打开过文件** 时才写 A。没装的工具不写支持。macOS / Linux 全部未测，表里不把「工具有该平台版本」写成「我们已经测过」。

| # | 工具 | 记录 | Windows | macOS | Linux | 读取 | 恢复 |
| - | -- | -- | -- | -- | -- | -- | -- |
| 1 | Claude Code | [claude-code.md](claude-code.md) | 已测 JSONL | 未测 | 未测 | A（仅限已测的 Windows 格式） | R1 未过版本门，不得写 |
| 2 | Cursor | [cursor.md](cursor.md) | 已测 SQLite 3.33.17 | 未测 | 未测 | A（仅限已测的库） | R3，直到往返通过 |
| 3 | Codex | [codex.md](codex.md) | 已测 JSONL | 未测 | 未测 | A（CLI 会话） | R1 未过版本门，不得写 |
| 4 | Antigravity / Gemini CLI | [antigravity-gemini-cli.md](antigravity-gemini-cli.md) | 未安装 | 未测 | 未测 | 不标 | R3 |
| 5 | Windsurf | [windsurf.md](windsurf.md) | 未安装 | 未测 | 未测 | 不标 | R3 |
| 6 | Cline | [cline.md](cline.md) | 未安装 | 未测 | 未测 | 不标 | R3 |
| 7 | Copilot | [copilot.md](copilot.md) | 未安装 GitHub Copilot | 未测 | 未测 | 不标 | R3 |
| 8 | OpenHands | [openhands.md](openhands.md) | 未安装 | 未测 | 未测 | 不标 | R3 |
| 9 | Devin | [devin.md](devin.md) | 无客户端 | 未测 | 未测 | 不标（云端假设未调 API） | R3 |
| 10 | Replit Agent | [replit-agent.md](replit-agent.md) | 无本地库 | 未测 | 未测 | C 仅限手工文件，见 [q3-q4.md](q3-q4.md) | R3 |
| 11 | Qoder | [qoder.md](qoder.md) | 未安装 | 未测 | 未测 | 不标 | R3 |
| 12 | TRAE | [trae.md](trae.md) | 未安装 | 未测 | 未测 | 不标 | R3 |
| 13 | CodeBuddy | [codebuddy.md](codebuddy.md) | 未安装 | 未测 | 未测 | 不标 | R3 |
| 14 | Kimi Code | [kimi-code.md](kimi-code.md) | 未安装 | 未测 | 未测 | 不标 | R3 |
| 15 | Comate | [comate.md](comate.md) | 未安装 | 未测 | 未测 | 不标 | R3 |
| 16 | ZCode | [zcode.md](zcode.md) | 未安装 | 未测 | 未测 | D | R3 |
| 17 | CodeGeeX | [codegeex.md](codegeex.md) | 未安装 | 未测 | 未测 | 不标 | R3 |
| 18 | MiniMax Code | [minimax-code.md](minimax-code.md) | 未安装 | 未测 | 未测 | D | R3 |
| 19 | CodeArts Snap | [codearts-snap.md](codearts-snap.md) | 未安装 | 未测 | 未测 | 不标 | R3 |
| 20 | Raccoon | [raccoon.md](raccoon.md) | 未安装 | 未测 | 未测 | 不标 | R3 |
| 21 | DeepSeek Harness | [deepseek-harness.md](deepseek-harness.md) | 已装 0.2.2-rc.5，无明文会话 | 未测 | 未测 | D | R3 |

样本会话数都还没有工具 UI 的人工计数。磁盘数字写在各篇记录里，不能当测试期望值。
