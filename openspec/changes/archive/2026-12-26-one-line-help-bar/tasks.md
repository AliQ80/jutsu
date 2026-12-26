# Tasks

## 1. jj status

- [x] 1.1 Add one function that turns the installed version into works, older, newer or unknown. Verify with table tests: 0.46.0, 0.46.1, 0.47.1, 0.45.0, 1.0.0, empty and unreadable text.
- [x] 1.2 Replace the version badge with the one-column mark from the spec and remove the unused yellow style. Verify glyph and colour for each state, and that no version number is in the bar.

## 2. One-line help bar

- [x] 2.1 Add middle shortening by terminal cells. Verify `jutsu-small-fixes` at 17, 13, 9, 7 and 6 columns, `jutsu` at 5 and 4, and a name with double-width characters.
- [x] 2.2 Fit the bar in the order in Design decision 1. Verify with a test over every focus pane, each combination of inputs, recall and toggle hints, copy success and failure, a short and a long folder name, and every width from 1 to 160: always one line, never wider than the terminal.
- [x] 2.3 Verify the limits by test: the folder `jutsu` is whole at 82 columns with basic composer hints and at 119 in the busiest case; all busiest hints are complete at 109 and end with `…` at 108; the mark and the complete copy feedback are visible at 80.
- [x] 2.4 Verify by test that the complete frame is exactly as tall as the terminal at 80×24 and 100×30 in the busiest case, with and without the update row.

## 3. About pop-up

- [x] 3.1 Return and store the release check's result (checking, current, newer, failed, source build). Verify each one by test, that only newer shows the update row, and that there is still one request.
- [x] 3.2 Show the folder, Jutsu status and jj status as in Design, Screens. Verify every status text by test, a 60-column folder name at 80 columns, and that the update actions stay visible at 80×24 during an update.

## 4. Final checks

- [x] 4.1 Run `gofmt -l .`, `go vet ./...` and `go test ./...`. The first prints nothing and the others pass.
- [x] 4.2 Run the app in a real terminal at 80, 100 and 120 columns with a long folder name. Verify that the bar takes one line, the top row stays visible, and `?` shows the full details.
- [x] 4.3 Check `AGENTS.md` and the docs for statements this change makes untrue, and correct any in this change.
