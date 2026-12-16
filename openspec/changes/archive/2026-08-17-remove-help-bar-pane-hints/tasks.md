## 1. Update Help-Bar Entries

- [x] 1.1 Remove the `scroll` and `pan` entries from the output-pane help-bar list, the `scroll` entry from the docs-pane list, and the `navigate` entry from the input-pane list.

## 2. Add Behavioral Coverage

- [x] 2.1 Extend `unit_helpbar_test.go` with focused output, docs, and input pane cases that assert the requested hints are absent and representative remaining hints are preserved.

## 3. Verify

- [x] 3.1 Run formatting and `go test ./...`, confirming help-bar layout and existing tests remain passing.
