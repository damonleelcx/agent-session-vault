# DeepSeek Harness（T-0.2.21，Q-2）

日期：2026-12-03。只看安装目录和用户数据文件名。没有打开 Cookies、Local State、LevelDB 的值。

## 产品形态

本机装了名为 **DeepSeek Harness** 的 Electron 桌面程序，不是一个尚不存在的名字。

| 项 | 实测 |
| -- | -- |
| 卸载登记名 | DeepSeek Harness |
| 登记版本 | 0.2.2-rc.5 |
| 安装目录 | `D:\DeepSeek Harness` |
| 主程序 | `DeepSeek Harness.exe` |
| `version` 文件 | 内容是 `44.7.0`（和登记版本不是同一个数，按 Electron 运行时版本理解，不当会话格式指纹） |
| 包 | `resources\app.asar`（约 209 MB）。没有解包 |
| 用户数据 | `%APPDATA%\@deepseek-ai\dsh-desktop` |

`desktop\settings.json` 只有一个键：`updates`。没有会话列表。

## 会话存储

在用户数据里没有找到 JSONL、也没有找到名为 session / chat 的 SQLite。能看到的是 Chromium 配置：`Local Storage\leveldb`、`Session Storage`、`Partitions\dsh-platform-<hash>\`、Cookies、Local State。

这些位置可能夹着登录态。本次没有打开。所以：

- 不能说「会话在 LevelDB 里」——没读
- 不能说「已加密」——没看到密文格式
- 能说的是：**没有可读的明文会话文件**

## 三平台

| Windows | macOS | Linux |
| -- | -- | -- |
| 已确认产品是 Electron 桌面应用，未找到明文会话 | 未测 | 未测 |

## 结论

- Q-2：DeepSeek Harness 是已安装的 Electron 桌面编码应用，版本登记 0.2.2-rc.5
- 读取：不是 A。明文会话文件不存在，LevelDB 未读。档位标 **D（本地产品已确认，会话格式未确认）**，不升 A，也不假装是云端 C
- 恢复：**R3**。没有可写回的已知文件格式
