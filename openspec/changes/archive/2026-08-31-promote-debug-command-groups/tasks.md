## 1. Promote the debug command groups

- [x] 1.1 Add `debug object` and `debug watchman` as command-pane entries under the Tools category, following the existing promoted `git remote` representation.
- [x] 1.2 Move the six object operations into `debug object` subcommands without changing their arguments, flags, descriptions, or input metadata.
- [x] 1.3 Move the four Watchman operations into `debug watchman` subcommands without changing their arguments, flags, descriptions, or input metadata.
- [x] 1.4 Confirm the resulting catalog no longer contains flattened `object <subcommand>` or `watchman <subcommand>` entries beneath `debug`.

## 2. Regression coverage

- [x] 2.1 Update the debug catalog test to assert the two promoted command entries and their complete child-subcommand lists.
- [x] 2.2 Add representative command-builder tests for `jj debug object view` and `jj debug watchman status`, including preservation of the object view input flag behavior.

## 3. Verification

- [x] 3.1 Run `go test ./...` and confirm the catalog shape and command composition tests pass.
- [x] 3.2 Run `go fmt ./...` if the edited Go files require formatting, then rerun the relevant tests.
