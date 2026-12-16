## 1. Choice-provider model

- [x] 1.1 Define the reusable choice-provider and picker-entry data needed to associate providers with input types while registering only `SORT_KEY`.
- [x] 1.2 Define the known sort fields, friendly labels, canonical jj values, direction states, and parsing/formatting rules for comma-separated values.
- [x] 1.3 Add parsing and formatting tests covering selection order and ascending/descending suffixes.

## 2. Picker interaction

- [x] 2.1 Add picker state to the model and open it from the focused input when `;` is pressed for a supported provider.
- [x] 2.2 Implement keyboard navigation, Space cycling, confirmation, cancellation, and restoration of the previously focused input.
- [x] 2.3 Make the `SORT_KEY` input picker-only so ordinary character input is not appended to the sort value.
- [x] 2.4 Initialize temporary picker state from the current known sort input and apply confirmed values; support values restored through the existing command snapshot.

## 3. Picker presentation

- [x] 3.1 Render the picker as a modal consistent with the existing backdrop, borders, selection styling, and help hints.
- [x] 3.2 Show selection priority and direction state clearly, including inline ranks, rank compaction, and the three-state Space cycle.
- [x] 3.3 Handle constrained terminal sizes without making the picker unusable.
- [x] 3.4 Add the main help-bar `; picker` hint only when the sort input is focused, and add modal hints for Space, Enter, and Esc.

## 4. Verification and future extension

- [x] 4.1 Add focused model/view tests for activation, picker-only behavior, cancellation, confirmation, priority display and compaction, help-bar visibility, and future unregistered input types.
- [x] 4.2 Run `go fmt ./...`, `go test ./...`, and `go vet ./...`.
- [x] 4.3 Manually exercise `jj bookmark list --sort` and `jj tag list --sort` through the TUI, including multiple keys and both directions.
