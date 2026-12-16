## 1. Replace derived-content horizontal scrolling

- [x] 1.1 Keep the output viewport populated with the original output lines and remove the per-pan content-rewrite path.
- [x] 1.2 Route right and left output navigation through the viewport's native horizontal offset while preserving the existing movement step and boundary behavior.
- [x] 1.3 Reset horizontal position when new command output replaces the current output, and re-clamp the position after viewport dimensions change.

## 2. Synchronize output rendering

- [x] 2.1 Use the raw output width for overflow detection and the viewport's effective horizontal offset for horizontal scrollbar thumb placement.
- [x] 2.2 Preserve the existing vertical scrollbar, output-pane height calculation, and reserved horizontal-scrollbar row without changing vertical offset during horizontal navigation.
- [x] 2.3 Verify ANSI styling and wide Unicode slicing remains aligned through the viewport's cell-aware rendering path.

## 3. Add regression coverage

- [x] 3.1 Add tests proving horizontal navigation leaves the vertical offset and visible rows unchanged from both the top and a vertically scrolled position.
- [x] 3.2 Add tests for left/right boundary clamping and right-then-left round trips.
- [x] 3.3 Add tests for horizontal scrollbar visibility and thumb movement, including ANSI-styled, wide-Unicode, and horizontally fitting output.

## 4. Verify the change

- [x] 4.1 Run gofmt on modified Go files and run the focused output-pane tests.
- [x] 4.2 Run `go test ./...` and manually verify horizontal navigation at the top and after vertical scrolling.

## 5. Eliminate tab-induced wrapping

- [x] 5.1 Add a consistent display-line normalization path that expands tabs before viewport measurement and rendering while retaining raw output for copying.
- [x] 5.2 Update output width, overflow layout, and viewport content synchronization to use the normalized display lines.
- [x] 5.3 Ensure every path that replaces visible output updates the normalized display content and resets or clamps horizontal position consistently.

## 6. Add tab-wrapping regression coverage

- [x] 6.1 Add tests using tab-indented diff-style lines that assert one visual row per source line at the origin and after horizontal panning.
- [x] 6.2 Add tests combining tab indentation with ANSI styling and verify row count, horizontal scrolling, and formatting remain stable.
- [x] 6.3 Run the focused output-pane tests and full Go test suite, then manually compare `jj diff` and `jj log` while panning.
