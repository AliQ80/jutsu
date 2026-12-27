# Tasks

## 1. Folder path

- [x] 1.1 Keep the full path in the model and add the `~` form (Design decisions 1 and 2). Verify with tests: home itself, a folder inside it, a folder outside it, a sibling whose name starts like the home folder, no home folder, and home at the filesystem root. Verify that the help bar still shows only the folder name.
- [x] 1.2 Shorten a long path from the start (Design decision 3). Verify with tests: exactly 62 cells is complete at 80 columns, 63 is shortened and keeps the last folder, one very long folder name, double-width characters, and that no line is wider than the terminal.

## 2. Versions and statuses

- [x] 2.1 Show the `v` as in Design decision 4. Verify with tests: `0.11.0`, `v0.11.0`, `0.12.0-rc1`, a `0.5.0` tag on a source build, and `dev`.
- [x] 2.2 Replace the two good statuses with a green `✓` and colour the others as in Design, Screens. Verify text and colour for all five Jutsu statuses and all four jj statuses, and that `✓` appears for no other status.
- [x] 2.3 Line up the statuses. Verify with versions of different lengths, such as `v0.9.0` and `v0.47.1`.

## 3. Layout

- [x] 3.1 Add the empty lines, the `docs` row and the blue labels as in Design, Screens, with new styles only in `styles.go`. Verify the row order and label colour by test, and that the title stays centred.
- [x] 3.2 Verify by test that the update actions stay visible and the pop-up fits at 80×24 during an update, and that a terminal too short for the full layout drops the empty lines and keeps the actions.

## 4. Final checks

- [x] 4.1 Run `gofmt -l .`, `go vet ./...` and `go test ./...`. The first prints nothing and the others pass.
- [x] 4.2 Run the app in a real terminal at 80×24 and 120×40, press `?`, and compare with Design, Screens, once in a folder inside home and once outside it.
- [x] 4.3 Check `AGENTS.md` and the docs for statements this change makes untrue, and correct any in this change.
