# G9 Claude Code 项目目录编码（T-0.7）

日期：2026-12-03。

## Windows（本机夹具级观察，不是三平台表）

规则与下列样本一致：路径里每个不属于 `[A-Za-z0-9]` 的字符换成 `-`。

| 平台 | cwd | 目录名 | 来源 |
| -- | -- | -- | -- |
| Windows | `D:\repos` | `D--repos` | `%USERPROFILE%\.claude\projects` 目录列表 |
| Windows | `D:\repos\roadmap` | `D--repos-roadmap` | 同上 |
| Windows | `D:\repos\Law-Med-agent` | `D--repos-Law-Med-agent` | 同上。原路径里的 `-` 本来就是 `-`，编码后仍是 `-`，所以不能从目录名无损还原 |

反斜杠和盘符冒号都会变成 `-`，所以 `D:\repos` 是 `D` + `-` + `-` + `repos`。

## macOS

未测。没有夹具。不抄文档里的 POSIX 规则来充数。

## Linux

未测。没有夹具。

## 结论

T-0.7 要求三平台对照表。现在只有 Windows 一行。**任务不勾。** 写适配器在另外两个平台的编码函数落地之前，不能按目标平台重算目录名。
