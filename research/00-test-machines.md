# T-0.1 测试机就绪

日期：2026-12-03。记录人：本机只读清点。没有改任何工具目录。

## 这台机器是什么

| 项 | 实测 |
| -- | -- |
| 操作系统报告 | `ProductName=Windows 10 Pro`，`DisplayVersion=26H2`，`CurrentBuild=26300` |
| 角色 | **日常开发机**。任务要求写入类测试只在可快照回滚的测试机上跑，这台机器不满足 |
| 快照回滚 | 没有。未发现可回滚的 Windows 11 虚拟机 |
| macOS | 没有 Apple 芯片实体机，也没有 Apple 硬件上的虚拟机。macOS 列全部标未测 |
| Linux | `wsl -l -v` 只有 `docker-desktop`（Running，WSL2）。没有 Ubuntu 发行版，没有可快照的 Linux 虚拟机 |
| Hyper-V 查询 | `Get-WindowsOptionalFeature` 需要管理员权限，本次没有提权，不能证明 Hyper-V 已装或未装 |

## 结论

**T-0.1 未就绪。** 三台测试机（可回滚的 Windows 11 虚拟机、macOS、Ubuntu 虚拟机）一台都没有。

按任务原文：缺任何一台，该平台的 §9 用例标为阻塞，M1 出口不过。因此：

- Windows / macOS / Linux 的 §9 写入类与三平台端到端，当前都是阻塞
- 日常开发机上只做了只读清点（目录是否存在、文件计数、JSON 键名、SQLite 表名与键前缀）
- 没有打开凭证文件的内容，没有把会话正文写进本仓库

各工具测试账号各 2 个：未准备。
