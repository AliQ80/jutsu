## 1. Correct menu argument composition

- [x] 1.1 Tokenize the resolved catalog subcommand Value/Name into separate argv elements in buildInvocation, keeping short and long display strings readable.
- [x] 1.2 Document the whitespace-separated syntax convention for catalog subcommand Value/Name without changing user input handling.

## 2. Verify affected choices and compatibility

- [x] 2.1 Add table-driven invocation regressions using the actual catalog for all seven help topics and util backend name; assert exact argv and short/long display strings.
- [x] 2.2 Add or extend coverage showing compound catalog syntax preserves adjacent literal input values containing spaces and shell metacharacters; retain single-token subcommand and variadic-input behavior.
- [x] 2.3 Run go test ./... and go vet ./..., and record the results.
- [x] 2.4 Manually select the seven help topics and util backend name in Jutsu, verifying successful output and readable command echoes.

## Verification results

- `go test ./...`: passed.
- `go vet ./...`: passed.
- Rebuilt Jutsu and exercised all eight choices in a dedicated tuios pane: all seven help topics displayed their documentation; `util backend name` returned `git`. Command echoes retained their readable syntax.
- `openspec validate fix-compound-menu-arguments --strict`: passed.
