## 1. Command Invocation Composition

- [x] 1.1 Compose promoted command names as separate executable path arguments while preserving short and long display strings.
- [x] 1.2 Add argv regression coverage for `git remote`, `git colocation`, `debug object`, and `debug watchman`, including representative subcommands and existing display/argument behavior.

## 2. Verification

- [x] 2.1 Run the relevant invocation and catalog unit tests, then run `go test ./...`.
