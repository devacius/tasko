# Tasko

Track up to ten active tasks. Build with Go 1.25.1 or later using `go build -o tasko .`. Run `./tasko` for the interactive prompt or use the same commands from a shell.

## Terminal demo

Use a fresh directory to try the full lifecycle.

```sh
export TASKO_FILE="$(mktemp -d)/demo.json"
./tasko add "Check release" "Run smoke tests"
./tasko add "Write notes"
./tasko change_status 1 IN_PROGRESS
./tasko complete 1
./tasko delete 1
./tasko add "Publish notes"
./tasko --json today
./tasko update 2 description "Include test results"
./tasko list
```

The remaining IDs are 2 and 3. Commands print JSON on success. Errors go to stderr with a nonzero exit. Quote names and descriptions containing spaces. The optional `--json` flag precedes the command.

`today` lists active tasks created on the current local date. Older undated tasks appear in `list`. Statuses are TODO, IN_PROGRESS and DONE. Reopen a completed task with TODO if there is room.

## Storage

The default path is `tasks.json` in the working directory. Tasko reads legacy arrays, then writes an object containing tasks and the next ID on the first edit. Invalid JSON or conflicting IDs stop the operation. Writers acquire a sibling .lock directory and replace the file with a synced temporary file. If a process is killed, remove its stale lock directory after confirming the writer has exited.

Run `go test ./...` for regression tests.

## License

MIT
