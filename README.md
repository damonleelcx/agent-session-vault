# asv

One program that keeps a local copy of coding-agent sessions. It reads Claude Code, Codex, and Cursor on this machine, stores the original bytes, and says so when a scan found nothing.

The archive lives in `~/.asv`. `asv` does not phone home.

## Commands

`asv init` creates the archive and records the Claude and Codex directories it can see. `--machine <id>` sets the machine id. `--root tool=path` adds a directory by hand.

`asv scan` copies new session bytes into the archive and prints GREEN, AMBER, or RED for each directory. A scan that saw no sessions exits with an error instead of a green report.

`asv doctor` lists each directory, its tool version, and whether it has sessions. Tools that stay on a handoff restore include the reason. If Claude Code has `cleanupPeriodDays` set, the report says so and does not change that setting.

`asv search <words>` prints matching session ids.

`asv show <id>` prints the stored turns. `asv show <id> --raw` prints the original bytes.

`asv restore <id> --to <dir>` prints what a restore would add. `--apply` writes a handoff file. `--apply --force` also writes a new Claude Code or Codex session file under `<dir>`. Unknown tool versions do not get a native file unless you pass `--force`. `asv restore --undo <id>` removes a restore that is still byte-for-byte what was written, and leaves a file alone when it has changed.

`asv export <id> --format md|html|json|bundle` writes one session. Text is redacted. `--age <pass>` seals a bundle. `asv import <file>` loads a bundle and keeps the source machine. A second import of the same session is skipped. Export scans the text again and stops when it finds a secret.

`asv ui` serves a page on `127.0.0.1`. The printed URL carries a token. Other hosts are refused. A session can preview a restore without writing it.

`asv schedule` prints the timer. `asv schedule install` prints the task, launchd plist, or systemd timer. `--apply` registers it. `asv schedule uninstall --apply` removes it.

`asv mcp install --config <file>` adds the local server and keeps the other servers.

`asv --version` prints the build version.

## Archive

```
~/.asv/
├── vault.db
├── blobs/
├── restore-backups/
└── config.toml
```

Set `ASV_HOME` to put the archive somewhere else.
