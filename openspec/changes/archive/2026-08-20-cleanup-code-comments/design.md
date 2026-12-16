## Context

See `proposal.md - Why` for the motivation. The current state: 19 `unit_*_test.go` files hold 316 comment lines, unevenly distributed. Four files (`unit_z_mux_integration_test.go` 29%, `unit_aboutmodal_test.go` 20.7%, `unit_modalbackdrop_test.go` 19.7%, `unit_globalflags_test.go` 20.5%) carry the bulk as multi-line header blocks that paraphrase the `func TestX…` name directly below them. The remaining files are lean (0–15%) and mostly hold load-bearing comments. There is no existing comment-style convention documented in `AGENTS.md` or elsewhere.

## Goals / Non-Goals

**Goals:**
- Establish a written, repeatable rule for what test comments are worth keeping, so future tests follow the same bar.
- Cut the comment-to-code ratio of the four high-ratio files to roughly the 9–13% range of the lean middle.
- Preserve every comment that carries information the code does not (helper godoc, inline intent for magic numbers / past-bug hazards / non-obvious preconditions).

**Non-Goals:**
- Touching production code (`model.go`, `view.go`, `jj_commands.go`, `styles.go`, `*_exec.go`, etc.).
- Changing any test logic, assertion, or test name — comment text only.
- Reformatting code, reordering tests, or renaming helpers.
- Imposing a comment style on the already-lean files (0–5%); they stay as-is.
- Writing a project-wide comment policy for production code; this governs `unit_*_test.go` only.

## Decisions

### D1: Three-bucket classification as the trim rule

**Decision:** Classify every comment into one of three buckets and act per bucket:

| Bucket | What it is | Action |
|---|---|---|
| **Helper godoc** | One-line `//` doc on a shared helper (`findCommand`, `syntheticModel`, `helpBarHints`, `tabDiffLines`, `categoryIndex`, `selectGlobalFlag`, `tabLineRow`, `flagConflictsPair`, etc.) | **Keep as-is.** Reused across files; earns its line. |
| **Test-header block** | Multi-line `//` block immediately above `func TestX…` that restates the test name | **Compress to one line holding only the *why*** (the hazard, the regression, the "differs from the obvious test because…"), or **delete entirely** where the test name is the whole story. |
| **Inline intent** | `//` inside a test body explaining a magic number, a precondition, a past-bug hazard, or why an assertion is meaningful | **Keep as-is.** This is the spec the code doesn't contain. |

**Rationale:** The bucket a comment falls into is mechanically detectable (position relative to `func Test`, content vs. name) and the action per bucket is unambiguous, so the trim is repeatable by a fixer lane without case-by-case judgment.

**Alternatives considered:**
- *Delete all test-header blocks outright.* Rejected: some headers carry a real *why* the name doesn't (e.g. "asserted through the real key-routing path, not by calling the handler directly"). Compressing preserves that signal.
- *A single ratio target (e.g. "≤10% everywhere").* Rejected: ratio is a symptom, not a rule. The bucket rule targets the actual bloat (restatement) and leaves load-bearing comments alone regardless of resulting ratio.

### D2: The "why-only" compression test for header blocks

**Decision:** A header block survives only if it answers a question the test name does not. Apply this test to each:

- Does it name a *hazard* the test guards against? → keep that clause.
- Does it name a *regression* / past bug? → keep that clause.
- Does it explain *how* the test differs from the obvious one (e.g. "via real key-routing, not a direct handler call")? → keep that clause.
- Does it only restate *what* the name already says? → cut.

Surviving clauses collapse to a single line. If no clause survives, the block is deleted.

**Example:**
```go
// Before (4 lines):
// Opening the global-options modal via "g" must freeze the backdrop and
// block composer input from reaching the underlying model while it's open —
// asserted through the real key-routing path, not by calling the handler
// directly.
func TestGlobalFlagsModalFreezesBackdropAndBlocksInput(t *testing.T) {

// After (1 line):
// via the real key-routing path, not a direct handler call.
func TestGlobalFlagsModalFreezesBackdropAndBlocksInput(t *testing.T) {
```

### D3: Scope by ratio, not by file count

**Decision:** Only the four files above ~15% ratio are in scope for trimming. Files already in the 0–15% band are left untouched — they have nothing to cut that wouldn't risk a load-bearing comment.

**Rationale:** The bloat is concentrated. Trimming lean files risks losing intent for near-zero ratio gain. The four target files account for ~60% of all comment lines across the unit suite.

**Alternatives considered:**
- *Trim every file to a uniform ratio.* Rejected: forces cuts in files where comments are already load-bearing.
- *Trim only the single worst file (`unit_modalbackdrop_test.go`).* Rejected: leaves three other high-ratio files inconsistent with the new rule.

### D4: Verification gate is `go test ./...`, not a comment-count check

**Decision:** The only correctness gate is `go test ./...` passing unchanged. A before/after comment-line count is reported as a sanity metric, not a pass/fail criterion.

**Rationale:** Comments don't affect compilation or behavior; the test suite is the proof that nothing else moved. A ratio target as a gate would pressure the editor to cut load-bearing comments to hit a number.

## Risks / Trade-offs

- **[Cutting a load-bearing header by mistake]** → Mitigation: the bucket rule keeps *inline intent* comments untouched, and header compression is gated by the "why-only" test (D2). A header that names a hazard or regression survives, compressed.
- **[Loss of context for future readers when a header is deleted]** → Mitigation: deletion only happens where the test name is the whole story — by definition, the name carries the context. Where the name is insufficient, the header survives (compressed).
- **[Inconsistent application across the four files]** → Mitigation: tasks.md specifies per-file work with the same bucket rule, and the trim is mechanical enough to delegate to a single fixer lane per file.
- **[Drift: new tests reintroduce verbose headers]** → Trade-off accepted. This change does not add a linter rule or AGENTS.md note; that would be a separate change if the pattern regresses. The bucket rule is captured here for reference.
