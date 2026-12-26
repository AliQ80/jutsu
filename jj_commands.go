//go:generate go run ./tools/gen-descriptions

package main

type Flag struct {
	Name             string
	Description      string
	Value            string   // primary deterministic execution spelling (e.g. "-A", "--operation") — command building always emits this
	Alias            string   // word alias from jj help, e.g. "after" for --insert-after — hand-authored, drift-checked by gen-descriptions; docs-only
	Alternates       []string // additional accepted spellings beyond Value/Name/Alias (e.g. "-d" for --onto), docs-only — never emitted
	ShortOnly        bool     // no long spelling exists (e.g. run -x): docs label shows just Value, never "--"+Name
	NoBarAlias       bool     // deprecated: the command bar always shows Value now; kept for struct compatibility
	InputType        string   // e.g. "REVSET", "PATH", "TEMPLATE" — populated by gen-descriptions
	Selected         bool
	RequiresInput    bool
	NeedsQuotes      bool
	Mandatory        bool     // always selected, cannot be deselected
	Interactive      bool     // selecting this flag makes the invocation open an editor/picker (TTY handoff)
	ConflictingFlags []string // Values of flags this flag cannot be combined with
}

type Arg struct {
	Name        string
	Description string
	Variadic    bool // true when jj help shows [NAME]... — populated by gen-descriptions
	Required    bool // true for <ARG> (angle-bracket) — must be supplied
}

type SubCommand struct {
	// Name and Value contain whitespace-separated command syntax tokens,
	// not shell-quoted text. Value overrides Name for execution when set.
	Name              string
	Alias             string // e.g. "a" for bookmark advance — populated by gen-descriptions
	Description       string
	Summary           string // one-line summary shown in the parent command's Subcommands listing — populated by gen-descriptions
	Value             string // overrides Name in the built command string when set
	Args              []Arg
	Flags             []Flag
	Interactive       bool     // always opens an editor/picker — runs via TTY handoff
	RequiredFlagGroup []string // Values of flags where at least one must be selected
	RequiredUsage     string   // required-flag portion of the Usage line, e.g. "<--onto|--insert-after|--insert-before>" — populated by gen-descriptions
	FlagsBeforeArgs   bool     // emit flags (with values) before positional args when building the command string
}

type Command struct {
	Name              string
	Alias             string // e.g. "st" for status — populated by gen-descriptions
	Description       string
	Args              []Arg
	SubCmds           []SubCommand
	Flags             []Flag
	Interactive       bool     // always opens an editor/picker — runs via TTY handoff
	RequiredFlagGroup []string // Values of flags where at least one must be selected
	RequiredUsage     string   // required-flag portion of the Usage line, e.g. "--revision <REVSETS> <--onto|...>" — populated by gen-descriptions
}

type Category struct {
	Name     string
	Commands []Command
}

func loadCategories() []Category {
	return []Category{
		{
			Name: "View",
			Commands: []Command{
				{
					Name:        "log",
					Description: "Show revision history\n\nRenders a graphical view of the project's history, ordered with children before parents. By default, the output only includes mutable revisions, along with some additional revisions for context. Use `jj log -r ::` to see all revisions. See [`jj help -k revsets`][revsets] for information about the syntax.\n\n[revsets]: https://docs.jj-vcs.dev/latest/revsets/\n\nSpans of revisions that are not included in the graph by `--revision` are rendered as a synthetic node labeled \"(elided revisions)\".\n\nThe working-copy commit is indicated by a `@` symbol in the graph. [Immutable revisions] have a `◆` symbol. Other commits have a `○` symbol. All of these symbols can be [customized][log node style].\n\n[Immutable revisions]: https://docs.jj-vcs.dev/latest/config/#set-of-immutable-commits\n\n[log node style]: https://docs.jj-vcs.dev/latest/config/#node-style",
					Args: []Arg{
						{Name: "FILESETS", Description: "Show revisions modifying the given paths", Variadic: true},
					},
					Flags: []Flag{
						{Name: "revision", Description: "Which revisions to show\n\nIf no paths nor revisions are specified, this defaults to the `revsets.log` setting.", Value: "-r", RequiresInput: true, InputType: "REVSETS"},
						{Name: "limit", Description: "Limit number of revisions to show\n\nApplied after revisions are filtered and reordered topologically, but before being reversed.", Value: "-n", RequiresInput: true, InputType: "LIMIT"},
						{Name: "reversed", Description: "Show revisions in the opposite order (older revisions first)", Value: "--reversed"},
						{Name: "no-graph", Description: "Show a flat list of revisions instead of a graph", Value: "-G"},
						{Name: "count", Description: "Print the number of commits instead of showing them", Value: "--count", ConflictingFlags: []string{"-s", "--stat", "--types", "--name-only", "--git", "--color-words", "--tool", "--context", "--ignore-all-space", "--ignore-space-change", "-G", "-p", "--reversed", "-T"}},
						{Name: "template", Description: "Render each revision using the given template\n\nRun `jj log -T` to list the built-in templates.\n\nAll 0-argument methods of the [`Commit` type][Commit] are available as keywords in the template expression. See [`jj help -k templates`][templates] for more information.\n\nIf not specified, this defaults to the `templates.log` setting.\n\n[Commit]: https://docs.jj-vcs.dev/latest/templates/#commit-type\n\n[templates]: https://docs.jj-vcs.dev/latest/templates/", Value: "-T", RequiresInput: true, InputType: "TEMPLATE"},
						{Name: "patch", Description: "Show patch", Value: "-p"},
						{Name: "summary", Description: "For each path, show only whether it was modified, added, or deleted", Value: "-s", ConflictingFlags: []string{"--stat", "--types", "--name-only"}},
						{Name: "stat", Description: "Show a histogram of the changes", Value: "--stat", ConflictingFlags: []string{"-s", "--types", "--name-only"}},
						{Name: "types", Description: "For each path, show only its type before and after\n\nThe diff is shown as two letters. The first letter indicates the type before and the second letter indicates the type after. '-' indicates that the path was not present, 'F' represents a regular file, `L' represents a symlink, 'C' represents a conflict, and 'G' represents a Git submodule.", Value: "--types", ConflictingFlags: []string{"-s", "--stat", "--name-only"}},
						{Name: "name-only", Description: "For each path, show only its path\n\nTypically useful for shell commands like: `jj diff -r @- --name-only | xargs perl -pi -e's/OLD/NEW/g`", Value: "--name-only", ConflictingFlags: []string{"-s", "--stat", "--types"}},
						{Name: "git", Description: "Show a Git-format diff", Value: "--git", ConflictingFlags: []string{"--color-words"}},
						{Name: "color-words", Description: "Show a word-level diff with changes indicated only by color", Value: "--color-words", ConflictingFlags: []string{"--git"}},
						{Name: "ignore-all-space", Description: "Ignore whitespace when comparing lines", Value: "--ignore-all-space", ConflictingFlags: []string{"--ignore-space-change"}},
						{Name: "ignore-space-change", Description: "Ignore changes in amount of whitespace when comparing lines", Value: "--ignore-space-change", ConflictingFlags: []string{"--ignore-all-space"}},
						{Name: "tool", Description: "Generate diff by external command\n\nA builtin format can also be specified as `:<name>`. For example, `--tool=:git` is equivalent to `--git`.", Value: "--tool", RequiresInput: true, InputType: "TOOL"},
						{Name: "context", Description: "Number of lines of context to show", Value: "--context", RequiresInput: true, InputType: "CONTEXT"},
					},
				},
				{
					Name:        "status",
					Alias:       "st",
					Description: "Show high-level repo status [default alias: st]\n\nThis includes:\n\n* The working copy commit and its parents, and a summary of the changes in the working copy (compared to the merged parents)\n\n* Conflicts in the working copy\n\n* [Conflicted bookmarks]\n\nNote: You can use `jj diff --summary -r <rev>` to see the changed files for a specific revision.\n\n[Conflicted bookmarks]: https://docs.jj-vcs.dev/latest/bookmarks/#conflicts",
					Args: []Arg{
						{Name: "FILESETS", Description: "Restrict the status display to these paths", Variadic: true},
					},
					Flags: []Flag{},
				},
				{
					Name:        "diff",
					Description: "Compare file contents between two revisions\n\nWith the `-r` option, shows the changes compared to the parent revision. If there are several parent revisions (i.e., the given revision is a merge), then they will be merged and the changes from the result to the given revision will be shown.\n\nWith the `--from` and/or `--to` options, shows the difference from/to the given revisions. If either is left out, it defaults to the working-copy commit. For example, `jj diff --from main` shows the changes from \"main\" (perhaps a bookmark name) to the working-copy commit.\n\nIf no option is specified, it defaults to `-r @`.",
					Args: []Arg{
						{Name: "FILESETS", Description: "Restrict the diff to these paths", Variadic: true},
					},
					Flags: []Flag{
						{Name: "revisions", Description: "Show changes in these revisions\n\nIf there are multiple revisions, then the total diff for all of them will be shown. For example, if you have a linear chain of revisions A..D, then `jj diff -r B::D` equals `jj diff --from A --to D`. Multiple heads and/or roots are supported, but gaps in the revset are not supported (e.g. `jj diff -r 'A|C'` in a linear chain A..C).\n\nIf a revision is a merge commit, this shows changes *from* the automatic merge of the contents of all of its parents *to* the contents of the revision itself.\n\nIf none of `-r`, `-f`, or `-t` is provided, then the default is `-r @`.", Value: "-r", RequiresInput: true, ConflictingFlags: []string{"--from", "--to"}, InputType: "REVSETS"},
						{Name: "from", Description: "Show changes from this revision\n\nIf none of `-r`, `-f`, or `-t` is provided, then the default is `-r @`.", Value: "-f", RequiresInput: true, ConflictingFlags: []string{"-r"}, InputType: "REVSET"},
						{Name: "to", Description: "Show changes to this revision\n\nIf none of `-r`, `-f`, or `-t` is provided, then the default is `-r @`.", Value: "-t", RequiresInput: true, ConflictingFlags: []string{"-r"}, InputType: "REVSET"},
						{Name: "summary", Description: "For each path, show only whether it was modified, added, or deleted", Value: "-s", ConflictingFlags: []string{"--stat", "--types", "--name-only"}},
						{Name: "stat", Description: "Show a histogram of the changes", Value: "--stat", ConflictingFlags: []string{"-s", "--types", "--name-only"}},
						{Name: "types", Description: "For each path, show only its type before and after\n\nThe diff is shown as two letters. The first letter indicates the type before and the second letter indicates the type after. '-' indicates that the path was not present, 'F' represents a regular file, `L' represents a symlink, 'C' represents a conflict, and 'G' represents a Git submodule.", Value: "--types", ConflictingFlags: []string{"-s", "--stat", "--name-only"}},
						{Name: "name-only", Description: "For each path, show only its path\n\nTypically useful for shell commands like: `jj diff -r @- --name-only | xargs perl -pi -e's/OLD/NEW/g`", Value: "--name-only", ConflictingFlags: []string{"-s", "--stat", "--types"}},
						{Name: "git", Description: "Show a Git-format diff", Value: "--git", ConflictingFlags: []string{"--color-words"}},
						{Name: "color-words", Description: "Show a word-level diff with changes indicated only by color", Value: "--color-words", ConflictingFlags: []string{"--git"}},
						{Name: "ignore-all-space", Description: "Ignore whitespace when comparing lines", Value: "-w", ConflictingFlags: []string{"-b"}},
						{Name: "ignore-space-change", Description: "Ignore changes in amount of whitespace when comparing lines", Value: "-b", ConflictingFlags: []string{"-w"}},
						{Name: "template", Description: "Render each file diff entry using the given template\n\nAll 0-argument methods of the [`TreeDiffEntry` type][TreeDiffEntry] are available as keywords in the template expression. See [`jj help -k templates`][templates] for more information.\n\n[TreeDiffEntry]: https://docs.jj-vcs.dev/latest/templates/#treediffentry-type\n\n[templates]: https://docs.jj-vcs.dev/latest/templates/", Value: "-T", RequiresInput: true, ConflictingFlags: []string{"-s", "--stat", "--types", "--name-only", "--git", "--color-words", "--tool"}, InputType: "TEMPLATE"},
						{Name: "tool", Description: "Generate diff by external command\n\nA builtin format can also be specified as `:<name>`. For example, `--tool=:git` is equivalent to `--git`.", Value: "--tool", RequiresInput: true, InputType: "TOOL"},
						{Name: "context", Description: "Number of lines of context to show", Value: "--context", RequiresInput: true, InputType: "CONTEXT"},
					},
				},
				{
					Name:        "show",
					Description: "Show revision metadata and diff",
					Args: []Arg{
						{Name: "REVSETS", Description: "Show changes in these revisions, compared to their parent(s) [default: @] [aliases: -r]", Variadic: true},
					},
					Flags: []Flag{
						{Name: "template", Description: "Render each revision using the given template\n\nAll 0-argument methods of the [`Commit` type][Commit] are available as keywords in the template expression. See [`jj help -k templates`][templates] for more information.\n\nIf not specified, this defaults to the `templates.show` setting.\n\n[Commit]: https://docs.jj-vcs.dev/latest/templates/#commit-type\n\n[templates]: https://docs.jj-vcs.dev/latest/templates/", Value: "-T", RequiresInput: true, InputType: "TEMPLATE"},
						{Name: "reversed", Description: "Show revisions in the opposite order (older revisions first)", Value: "--reversed"},
						{Name: "no-patch", Description: "Do not show the patch", Value: "--no-patch", ConflictingFlags: []string{"-s", "--stat", "--types", "--name-only", "--git", "--color-words", "--tool", "--context", "-w", "-b"}},
						{Name: "summary", Description: "For each path, show only whether it was modified, added, or deleted", Value: "-s", ConflictingFlags: []string{"--stat", "--types", "--name-only"}},
						{Name: "stat", Description: "Show a histogram of the changes", Value: "--stat", ConflictingFlags: []string{"-s", "--types", "--name-only"}},
						{Name: "types", Description: "For each path, show only its type before and after\n\nThe diff is shown as two letters. The first letter indicates the type before and the second letter indicates the type after. '-' indicates that the path was not present, 'F' represents a regular file, `L' represents a symlink, 'C' represents a conflict, and 'G' represents a Git submodule.", Value: "--types", ConflictingFlags: []string{"-s", "--stat", "--name-only"}},
						{Name: "name-only", Description: "For each path, show only its path\n\nTypically useful for shell commands like: `jj diff -r @- --name-only | xargs perl -pi -e's/OLD/NEW/g`", Value: "--name-only", ConflictingFlags: []string{"-s", "--stat", "--types"}},
						{Name: "git", Description: "Show a Git-format diff", Value: "--git", ConflictingFlags: []string{"--color-words"}},
						{Name: "color-words", Description: "Show a word-level diff with changes indicated only by color", Value: "--color-words", ConflictingFlags: []string{"--git"}},
						{Name: "ignore-all-space", Description: "Ignore whitespace when comparing lines", Value: "-w", ConflictingFlags: []string{"-b"}},
						{Name: "ignore-space-change", Description: "Ignore changes in amount of whitespace when comparing lines", Value: "-b", ConflictingFlags: []string{"-w"}},
						{Name: "tool", Description: "Generate diff by external command\n\nA builtin format can also be specified as `:<name>`. For example, `--tool=:git` is equivalent to `--git`.", Value: "--tool", RequiresInput: true, InputType: "TOOL"},
						{Name: "context", Description: "Number of lines of context to show", Value: "--context", RequiresInput: true, InputType: "CONTEXT"},
					},
				},
				{
					Name:        "evolog",
					Alias:       "evolution-log",
					Description: "Show how a change has evolved over time\n\nLists the previous commits which a change has pointed to. The current commit of a change evolves when the change is updated, rebased, etc.",
					Flags: []Flag{
						{Name: "revisions", Description: "Follow changes from these revisions\n\nDefault value: `@`", Value: "-r", RequiresInput: true, InputType: "REVSETS"},
						{Name: "limit", Description: "Limit number of revisions to show\n\nApplied after revisions are reordered topologically, but before being reversed.", Value: "-n", RequiresInput: true, InputType: "LIMIT"},
						{Name: "reversed", Description: "Show revisions in the opposite order (older revisions first)", Value: "--reversed"},
						{Name: "no-graph", Description: "Show a flat list of revisions instead of a graph", Value: "-G"},
						{Name: "template", Description: "Render each revision using the given template\n\nAll 0-argument methods of the [`CommitEvolutionEntry` type][CommitEvolutionEntry] are available as keywords in the template expression. See [`jj help -k templates`][templates] for more information.\n\nIf not specified, this defaults to the `templates.evolog` setting.\n\n[CommitEvolutionEntry]: https://docs.jj-vcs.dev/latest/templates/#commitevolutionentry-type\n\n[templates]: https://docs.jj-vcs.dev/latest/templates/", Value: "-T", RequiresInput: true, InputType: "TEMPLATE"},
						{Name: "patch", Description: "Show patch compared to the previous version of this change\n\nIf the previous version has different parents, it will be temporarily rebased to the parents of the new version, so the diff is not contaminated by unrelated changes.", Value: "-p"},
						{Name: "summary", Description: "For each path, show only whether it was modified, added, or deleted", Value: "-s", ConflictingFlags: []string{"--stat", "--types", "--name-only"}},
						{Name: "stat", Description: "Show a histogram of the changes", Value: "--stat", ConflictingFlags: []string{"-s", "--types", "--name-only"}},
						{Name: "types", Description: "For each path, show only its type before and after\n\nThe diff is shown as two letters. The first letter indicates the type before and the second letter indicates the type after. '-' indicates that the path was not present, 'F' represents a regular file, `L' represents a symlink, 'C' represents a conflict, and 'G' represents a Git submodule.", Value: "--types", ConflictingFlags: []string{"-s", "--stat", "--name-only"}},
						{Name: "name-only", Description: "For each path, show only its path\n\nTypically useful for shell commands like: `jj diff -r @- --name-only | xargs perl -pi -e's/OLD/NEW/g`", Value: "--name-only", ConflictingFlags: []string{"-s", "--stat", "--types"}},
						{Name: "git", Description: "Show a Git-format diff", Value: "--git", ConflictingFlags: []string{"--color-words"}},
						{Name: "color-words", Description: "Show a word-level diff with changes indicated only by color", Value: "--color-words", ConflictingFlags: []string{"--git"}},
						{Name: "ignore-all-space", Description: "Ignore whitespace when comparing lines", Value: "--ignore-all-space", ConflictingFlags: []string{"--ignore-space-change"}},
						{Name: "ignore-space-change", Description: "Ignore changes in amount of whitespace when comparing lines", Value: "--ignore-space-change", ConflictingFlags: []string{"--ignore-all-space"}},
						{Name: "tool", Description: "Generate diff by external command\n\nA builtin format can also be specified as `:<name>`. For example, `--tool=:git` is equivalent to `--git`.", Value: "--tool", RequiresInput: true, InputType: "TOOL"},
						{Name: "context", Description: "Number of lines of context to show", Value: "--context", RequiresInput: true, InputType: "CONTEXT"},
					},
				},
				{
					Name:        "interdiff",
					Description: "Show differences between the diffs of two revisions\n\nThis is like running `jj diff -r` on each change, then comparing those results. It answers: \"How do the modifications introduced by revision A differ from the modifications introduced by revision B?\"\n\nFor example, if two changes both add a feature but implement it differently, `jj interdiff --from @- --to other` shows what one implementation adds or removes that the other doesn't.\n\nA common use of this command is to compare how a change has changed since the last push to a remote:\n\n  This command is different from `jj diff --from A --to B`, which compares file contents directly. `interdiff` compares what the changes do in terms of their patches, rather than their file contents. This makes a difference when the two revisions have different parents: `jj diff --from A --to B` will include the changes between their parents while `jj interdiff --from A --to B` will not.\n\n  Technically, this works by rebasing `--from` onto `--to`'s parents and comparing the result to `--to`.\n\n  To see the changes throughout the whole evolution of a change instead of between just two revisions, use `jj evolog -p` instead.",
					Args: []Arg{
						{Name: "FILESETS", Description: "Restrict the diff to these paths", Variadic: true},
					},
					Flags: []Flag{
						{Name: "from", Description: "The first revision to compare (default: @)", Value: "-f", RequiresInput: true, Mandatory: true, Selected: true, InputType: "REVSET"},
						{Name: "to", Description: "The second revision to compare (default: @)", Value: "-t", RequiresInput: true, Mandatory: true, Selected: true, InputType: "REVSET"},
						{Name: "summary", Description: "For each path, show only whether it was modified, added, or deleted", Value: "-s", ConflictingFlags: []string{"--stat", "--types", "--name-only"}},
						{Name: "stat", Description: "Show a histogram of the changes", Value: "--stat", ConflictingFlags: []string{"-s", "--types", "--name-only"}},
						{Name: "types", Description: "For each path, show only its type before and after\n\nThe diff is shown as two letters. The first letter indicates the type before and the second letter indicates the type after. '-' indicates that the path was not present, 'F' represents a regular file, `L' represents a symlink, 'C' represents a conflict, and 'G' represents a Git submodule.", Value: "--types", ConflictingFlags: []string{"-s", "--stat", "--name-only"}},
						{Name: "name-only", Description: "For each path, show only its path\n\nTypically useful for shell commands like: `jj diff -r @- --name-only | xargs perl -pi -e's/OLD/NEW/g`", Value: "--name-only", ConflictingFlags: []string{"-s", "--stat", "--types"}},
						{Name: "git", Description: "Show a Git-format diff", Value: "--git", ConflictingFlags: []string{"--color-words"}},
						{Name: "color-words", Description: "Show a word-level diff with changes indicated only by color", Value: "--color-words", ConflictingFlags: []string{"--git"}},
						{Name: "ignore-all-space", Description: "Ignore whitespace when comparing lines", Value: "-w", ConflictingFlags: []string{"-b"}},
						{Name: "ignore-space-change", Description: "Ignore changes in amount of whitespace when comparing lines", Value: "-b", ConflictingFlags: []string{"-w"}},
						{Name: "tool", Description: "Generate diff by external command\n\nA builtin format can also be specified as `:<name>`. For example, `--tool=:git` is equivalent to `--git`.", Value: "--tool", RequiresInput: true, InputType: "TOOL"},
						{Name: "context", Description: "Number of lines of context to show", Value: "--context", RequiresInput: true, InputType: "CONTEXT"},
					},
				},
				{
					Name:        "file",
					Description: "File operations",
					SubCmds: []SubCommand{
						{
							Summary: "List files in a revision", Name: "list",
							Description: "List files in a revision",
							Args: []Arg{
								{Name: "FILESETS", Description: "Only list files matching these prefixes (instead of all files)", Variadic: true},
							},
							Flags: []Flag{
								{Name: "revision", Description: "The revision to list files in\n\nDefault value: `@`", Value: "-r", RequiresInput: true, InputType: "REVSET"},
								{Name: "template", Description: "Render each file entry using the given template\n\nAll 0-argument methods of the [`TreeEntry` type][TreeEntry] are available as keywords in the template expression. See [`jj help -k templates`][templates] for more information.\n\nThe default template can be set by the `templates.file_list` setting.\n\n[TreeEntry]: https://docs.jj-vcs.dev/latest/templates/#treeentry-type\n\n[templates]: https://docs.jj-vcs.dev/latest/templates/", Value: "-T", RequiresInput: true, InputType: "TEMPLATE"},
							},
						},
						{
							Summary: "Print contents of files in a revision", Name: "show",
							Description: "Print contents of files in a revision\n\nIf the given path is a directory, files in the directory will be visited recursively.",
							Args: []Arg{
								{Name: "FILESETS", Description: "Paths to print", Variadic: true, Required: true},
							},
							Flags: []Flag{
								{Name: "revision", Description: "The revision to get the file contents from\n\nDefault value: `@`", Value: "-r", RequiresInput: true, InputType: "REVSET"},
								{Name: "template", Description: "Render each file metadata using the given template\n\nAll 0-argument methods of the [`TreeEntry` type][TreeEntry] are available as keywords in the template expression. See [`jj help -k templates`][templates] for more information.\n\nIf not specified, this defaults to the `templates.file_show` setting.\n\n[TreeEntry]: https://docs.jj-vcs.dev/latest/templates/#treeentry-type\n\n[templates]: https://docs.jj-vcs.dev/latest/templates/", Value: "-T", RequiresInput: true, InputType: "TEMPLATE"},
							},
						},
						{
							Summary: "Show the source change for each line of the target file", Name: "annotate",
							Description: "Show the source change for each line of the target file.\n\nAnnotates a revision line by line. Each line includes the source change that introduced the associated line. A path to the desired file must be provided.",
							Args: []Arg{
								{Name: "PATH", Description: "the file to annotate", Required: true},
							},
							Flags: []Flag{
								{Name: "revision", Description: "an optional revision to start at", Value: "-r", RequiresInput: true, InputType: "REVSET"},
								{Name: "template", Description: "Render each line using the given template\n\nAll 0-argument methods of the [`AnnotationLine` type][AnnotationLine] are available as keywords in the template expression. See [`jj help -k templates`][templates] for more information.\n\nIf not specified, this defaults to the `templates.file_annotate` setting.\n\n[AnnotationLine]: https://docs.jj-vcs.dev/latest/templates/#annotationline-type\n\n[templates]: https://docs.jj-vcs.dev/latest/templates/", Value: "-T", RequiresInput: true, InputType: "TEMPLATE"},
							},
						},
						{
							Summary: "Search for content in files", Name: "search",
							Description: "Search for content in files\n\nPrints each line that matches the specified pattern, prefixed by the file path. Use `--name-only` to print only the file paths.",
							Args: []Arg{
								{Name: "FILESETS", Description: "Only search files matching these prefixes (instead of all files)", Variadic: true},
							},
							Flags: []Flag{
								{Name: "pattern", Description: "The pattern to search for in a single line\n\nIt is a [string pattern syntax] like `kind:pattern`.  The kind defaults to regex when omitted.\n\nIf it is a glob pattern, the whole line must match the pattern, so you may want to pass something like `--pattern 'glob:*foo*'`.\n\n[string pattern syntax]: https://docs.jj-vcs.dev/latest/revsets/#string-patterns", Value: "-p", RequiresInput: true, Mandatory: true, Selected: true, InputType: "PATTERN"},
								{Name: "revision", Description: "The revision to search files in\n\nDefault value: `@`", Value: "-r", RequiresInput: true, InputType: "REVSET"},
								{Name: "name-only", Description: "Print only the paths of files that contain a match, not the matched lines", Value: "--name-only", ConflictingFlags: []string{"-n"}},
								{Name: "line-number", Description: "Prefix each matched line with its 1-based line number within the file", Value: "-n", ConflictingFlags: []string{"--name-only"}},
								{Name: "binary-as-text", Description: "Treat binary files as text, matching and printing raw bytes even if they contain null bytes", Value: "--binary-as-text", ConflictingFlags: []string{"--skip-binary"}},
								{Name: "skip-binary", Description: "Skip binary files entirely", Value: "--skip-binary", ConflictingFlags: []string{"--binary-as-text"}},
							},
						},
					},
				},
				{
					Name:        "root",
					Description: "Show the current workspace root directory (shortcut for `jj workspace root`)",
					Flags:       []Flag{},
				},
				{
					Name:        "bisect",
					Description: "Find a bad revision by bisection",
					SubCmds: []SubCommand{
						{
							Summary: "Run a given command to find the first bad revision", Name: "run",
							Description: "Run a given command to find the first bad revision\n\nUses binary search to find the first \"bad\" revision. Revisions are evaluated by running the given command (see the documentation for `<COMMAND>` for details).\n\nIt is assumed that if a given revision is \"bad\", then all its descendants in the input range are also \"bad\". Pass `--find-good` to invert this assumption: if a given revision is \"good\", all of its descendants are assumed to be \"good\". `jj bisect run` will then look for the first \"good\" revision.\n\nHint: You can pass your shell as the command, then run manual tests in a script. When you're done, make sure to exit the shell with an appropriate error code depending on the desired outcome (e.g., `exit 0` to mark the revision as \"good\").\n\nExample: To run `cargo test` with the changes from revision `xyz` applied:\n\n  jj bisect run --range v1.0..main -- bash -c \"jj duplicate xyz -B @ &&\n  cargo test\"",
							Args: []Arg{
								{Name: "COMMAND", Description: "Command to run to determine the status of a revision\n\nEach revision being checked will be directly edited (will become the current working copy) before running this command. The exit status of the command will be used to mark revisions as \"good\" or \"bad\": status 0 means \"good\", 125 means to skip the revision, 127 (command not found) will abort the bisection, and any other non-zero exit status means the revision is \"bad\".\n\nIn order for bisection to be meaningful, `COMMAND` must succeed for every revision in `heads(REVSETS)`, and it must fail for every revision in `parents(connected(REVSETS)) ~ connected(REVSETS)`; if you are using `--find-good`, these checks are reversed. (Visit <https://docs.jj-vcs.dev/latest/revsets/> for more information about the jj revset language.)\n\nThe target's commit ID is available to the command in the `$JJ_BISECT_TARGET` environment variable."},
								{Name: "ARGS", Description: "Arguments to pass to the command\n\nHint: Use a `--` separator to allow passing arguments starting with `-`. For example: `jj bisect run --range=... -- test -f some-file`.", Variadic: true},
							},
							Flags: []Flag{
								{Name: "range", Description: "Range of revisions to bisect (can be repeated)\n\nThis is typically a range like `v1.0..main`. The heads of the range are assumed to be bad. Ancestors of the range that are not also in the range are assumed to be good.\n\nThe union of all given ranges are used as the input for the bisection.", Value: "-r", RequiresInput: true, Mandatory: true, InputType: "REVSETS"},
								{Name: "find-good", Description: "Find the first good revision instead\n\nNormally, `jj bisect run` looks for a revision in the provided `REVSETS` that's bad and whose parents are good. With `--find-good`, `jj bisect run` instead finds a commit that's good and whose parents are bad.\n\n`COMMAND` is still expected to exit with code 0 if and only if the revision is good.\n\nDefault value: `false`", Value: "--find-good"},
								{Name: "command", Description: "Deprecated. Use positional arguments instead", Value: "--command", RequiresInput: true, InputType: "COMMAND"},
								{Name: "trust-endpoints", Description: "Skip the pre-bisection checks\n\nBy default, `COMMAND` will be run on every revision `jj bisect run` assumes to be good or bad before bisection actually begins, as detailed under the documentation for `COMMAND`. This flag disables these checks.", Value: "--trust-endpoints"},
							},
						},
					},
				},
			},
		},
		{
			Name: "Change",
			Commands: []Command{
				{
					Name:        "commit",
					Alias:       "ci",
					Description: "Update the description and create a new change on top [default alias: ci]\n\nWhen called without path arguments or `--interactive`, `jj commit` is equivalent to `jj describe` followed by `jj new`.\n\nWhen using `--interactive` or path arguments, the selected changes stay in the current commit while the remaining changes are moved to a new working-copy commit on top. This is very similar to `jj split`. Differences include:\n\n* `jj commit` is not interactive by default (it selects all changes).\n\n* `jj commit` doesn't have a `-r` option. It always acts on the working-copy commit (@).\n\n* `jj split` (without `-o`/`-A`/`-B`) will move bookmarks forward from the old change to the child change. `jj commit` doesn't move bookmarks forward.\n\n* `jj split` allows you to move the selected changes to a different destination with `-o`/`-A`/`-B`.",
					Args: []Arg{
						{Name: "FILESETS", Description: "Put these paths in the current commit", Variadic: true},
					},
					Flags: []Flag{
						{Name: "message", Description: "The change description to use (don't open editor)", Value: "-m", RequiresInput: true, NeedsQuotes: true, InputType: "MESSAGE"},
						{Name: "interactive", Description: "Interactively choose which changes to include in the current commit", Value: "-i", Interactive: true},
						{Name: "editor", Description: "Open an editor to edit the change description\n\nForces an editor to open when using `--message` to allow the message to be edited afterwards.", Value: "--editor", Interactive: true},
						{Name: "tool", Description: "Specify diff editor to be used (implies --interactive)", Value: "--tool", RequiresInput: true, InputType: "TOOL", Interactive: true},
					},
				},
				{
					Name:        "new",
					Description: "Create a new, empty change and (by default) edit it in the working copy\n\nBy default, `jj` will edit the new change, making the [working copy] represent the new commit. This can be avoided with `--no-edit`.\n\nNote that you can create a merge commit by specifying multiple revisions as argument. For example, `jj new @ main` will create a new commit with the working copy and the `main` bookmark as parents.\n\n[working copy]: https://docs.jj-vcs.dev/latest/working-copy/",
					Args: []Arg{
						{Name: "REVSETS", Description: "Parent(s) of the new change [default: @] [aliases: -o, -r]", Variadic: true},
					},
					Flags: []Flag{
						{Name: "message", Description: "The change description to use", Value: "-m", RequiresInput: true, NeedsQuotes: true, InputType: "MESSAGE"},
						{Name: "insert-after", Description: "Insert the new change after the given commit(s)\n\nExample: `jj new --insert-after A` creates a new change between `A` and its children:\n\n              B   C\n               \\ /\n  B   C   =>    @\n   \\ /          |\n    A           A\n\nSpecifying `--insert-after` multiple times will relocate all children of the given commits.\n\nExample: `jj new --insert-after A --insert-after X` creates a change with `A` and `X` as parents, and rebases all children on top of the new change:\n\n              B   Y\n               \\ /\n  B  Y    =>    @\n  |  |         / \\\n  A  X        A   X", Value: "-A", Alias: "after", RequiresInput: true, InputType: "REVSETS"},
						{Name: "insert-before", Description: "Insert the new change before the given commit(s)\n\nExample: `jj new --insert-before C` creates a new change between `C` and its parents:\n\n                 C\n                 |\n    C     =>     @\n   / \\          / \\\n  A   B        A   B\n\n`--insert-after` and `--insert-before` can be combined.\n\nExample: `jj new --insert-after A --insert-before D`:\n\n  D            D\n  |           / \\\n  C          |   C\n  |    =>    @   |\n  B          |   B\n  |           \\ /\n  A            A\n\nSimilar to `--insert-after`, you can specify `--insert-before` multiple times.", Value: "-B", Alias: "before", RequiresInput: true, InputType: "REVSETS"},
						{Name: "no-edit", Description: "Do not edit the newly created change", Value: "--no-edit", ConflictingFlags: []string{"--edit"}},
						{Name: "edit", Description: "No-op flag to pair with --no-edit", Value: "--edit", ConflictingFlags: []string{"--no-edit"}},
					},
				},
				{
					Name:        "describe",
					Alias:       "desc",
					Description: "Update the change description or other metadata [default alias: desc]\n\nStarts an editor to let you edit the description of changes. Set `ui.editor` to customize your editor. See `jj help -k config` or the [editor docs] for more information on how the editor is chosen.\n\n[editor docs]: https://docs.jj-vcs.dev/latest/config/#editor",
					Args: []Arg{
						{Name: "REVSETS", Description: "The revision(s) whose description to edit (default: @) [aliases: -r]", Variadic: true},
					},
					Flags: []Flag{
						{Name: "message", Description: "The change description to use (don't open editor)\n\nIf multiple revisions are specified, the same description will be used for all of them.", Value: "-m", RequiresInput: true, NeedsQuotes: true, ConflictingFlags: []string{"--stdin"}, InputType: "MESSAGE"},
						{Name: "stdin", Description: "Read the change description from stdin\n\nIf multiple revisions are specified, the same description will be used for all of them.", Value: "--stdin", ConflictingFlags: []string{"-m"}},
						{Name: "editor", Description: "Open an editor to edit the change description\n\nForces an editor to open when using `--stdin` or `--message` to allow the message to be edited afterwards.", Value: "--editor", Interactive: true},
					},
				},
				{
					Name:        "resolve",
					Description: "Resolve conflicted files with an external merge tool\n\nOnly conflicts that can be resolved with a 3-way merge are supported by most merge tools. See docs for merge tool configuration instructions. External merge tools will be invoked for each conflicted file one-by-one until all conflicts are resolved. To stop resolving conflicts, exit the merge tool without making any changes.\n\nThe built-in `:editor` tool opens the conflicted file with conflict markers in your text editor (`ui.editor`). Conflicts with any number of sides are supported, and conflict markers left in the file are kept as a partially resolved conflict.\n\nNote that conflicts can also be resolved without using this command. You may edit the conflict markers in the conflicted file directly with a text editor.",
					Args: []Arg{
						{Name: "FILESETS", Description: "Only resolve conflicts in these paths. You can use the `--list` argument to find paths to use here", Variadic: true},
					},
					Flags: []Flag{
						{Name: "list", Description: "Instead of resolving conflicts, list all the conflicts", Value: "-l", ConflictingFlags: []string{"--tool"}},
						{Name: "revision", Description: "Default value: `@`", Value: "-r", RequiresInput: true, InputType: "REVSET"},
						{Name: "tool", Description: "Specify 3-way merge tool to be used\n\nThe built-in merge tool `:editor` opens the conflict markers in your text editor. The built-in merge tools `:ours` and `:theirs` can be used to choose side #1 and side #2 of the conflict respectively.", Value: "--tool", RequiresInput: true, InputType: "TOOL", Interactive: true, ConflictingFlags: []string{"-l"}},
					},
				},
				{
					Name:        "restore",
					Description: "Restore paths from another revision\n\nThat means that the paths get the same content in the destination (`--into`) as they had in the source (`--from`). This is typically used for undoing changes to some paths in the working copy (`jj restore <paths>`).\n\nIf only one of `--from` or `--into` is specified, the other one defaults to the working copy.\n\nWhen neither `--from` nor `--into` is specified, the command restores into the working copy from its parent(s). `jj restore` without arguments is similar to `jj abandon`, except that it leaves an empty revision with its description and other metadata preserved.\n\nSee `jj diffedit` if you'd like to restore portions of files rather than entire files.",
					Args: []Arg{
						{Name: "FILESETS", Description: "Restore only these paths (instead of all paths)", Variadic: true},
					},
					Flags: []Flag{
						{Name: "from", Description: "Revision to restore from (source)", Value: "-f", RequiresInput: true, ConflictingFlags: []string{"-c"}, InputType: "REVSET"},
						{Name: "into", Description: "Revision to restore into (destination)", Value: "-t", Alias: "to", RequiresInput: true, ConflictingFlags: []string{"-c"}, InputType: "REVSET"},
						{Name: "changes-in", Description: "Undo the changes in a revision as compared to the merge of its parents.\n\nThis undoes the changes that can be seen with `jj diff -r REVSET`. If `REVSET` only has a single parent, this option is equivalent to `jj restore --into REVSET --from REVSET-`.\n\nThe default behavior of `jj restore` is equivalent to `jj restore --changes-in @`.", Value: "-c", RequiresInput: true, ConflictingFlags: []string{"-t", "-f"}, InputType: "REVSET"},
						{Name: "interactive", Description: "Interactively choose which parts to restore", Value: "-i", Interactive: true},
						{Name: "tool", Description: "Specify diff editor to be used (implies --interactive)", Value: "--tool", RequiresInput: true, InputType: "TOOL", Interactive: true},
						{Name: "restore-descendants", Description: "Preserve the content (not the diff) when rebasing descendants", Value: "--restore-descendants"},
					},
				},
				{
					Name:        "fix",
					Description: "Update files with formatting fixes or other changes\n\nThe primary use case for this command is to apply the results of automatic code formatting tools to revisions that may not be properly formatted yet. It can also be used to modify files with other tools like `sed` or `sort`.\n\nThe modification made by `jj fix` can be reviewed by `jj op show -p`.\n\n### How it works\n\nThe changed files in the given revisions will be updated with any fixes determined by passing their file content through any external tools the user has configured for those files. Descendants will also be updated by passing their versions of the same files through the same tools, which will ensure that the fixes are not lost. This will never result in new conflicts. Files with existing conflicts will be updated on all sides of the conflict, which can potentially increase or decrease the number of conflict markers.\n\n### Deduplication\n\nWhen fixing multiple commits, if the same file content appears at the same path in different commits, the tool is run only once and the result is reused. This means that tools used with `jj fix` must produce deterministic output.\n\n### Configuration\n\nSee `jj help -k config` chapter `Code formatting and other file content transformations` to understand how to configure your tools.\n\n### Execution example\n\nLet's consider the following configuration. We have two code formatters (`clang-format` and `black`), which apply to three different file extensions (`.cc`, `.h`, and `.py`):\n\n  [fix.tools.clang-format]\n  command = [\"/usr/bin/clang-format\", \"--assume-filename=$path\"]\n  patterns = [\"glob:'**/*.cc'\",\n              \"glob:'**/*.h'\"]\n\n  [fix.tools.black]\n  command = [\"/usr/bin/black\", \"-\", \"--stdin-filename=$path\"]\n  patterns = [\"glob:'**/*.py'\"]\n\nNow, let's see what would happen to the following history, when executing `jj fix`.\n\n  C (mutable)\n  |  Modifies file: foo.py\n  |\n  B @ (working copy - mutable)\n  |  Modifies file: README.md\n  |\n  A (mutable)\n  |  Modifies files: src/bar.cc and src/bar.h\n  |\n  X (immutable)\n\nBy default, `jj fix` will modify revisions that match the revset `reachable(@, mutable())` (see `jj help -k revsets`), which corresponds to the revisions `A`, `B` and `C` here.\n\nThe following operations will then happen:\n\n- For revision `A`, the contents from this revision for files `src/bar.cc` and `src/bar.h` will be provided to `clang-format`, and the resulting output will be used to recreate revision `A`, which we will call `A'`. All other files are untouched. - For revision `B`, the same thing happens for files `src/bar.cc` and `src/bar.h`. Their contents from revision `B` will go through `clang-format`. The file `README.md`, same as all other files, is untouched as no pattern matches it. We obtain revision `B'`. - For revision `C`, the files `src/bar.cc` and `src/bar.h` go through `clang-format` and the file `foo.py` is fixed using `black`. All other files are untouched. We obtain revision `C'`.\n\n  C (mutable)                    /-> C'\n  |  src/bar.cc -> clang-format -|   |\n  |  src/bar.h --> clang-format -|   |\n  |  foo.py -----> black --------|   |\n  |  * --------------------------/   |\n  |                                  |\n  B @ (working copy - mutable)   /-> B' @\n  |  src/bar.cc -> clang-format -|   |\n  |  src/bar.h --> clang-format -|   |\n  |  * --------------------------|   |\n  |                                  |\n  A (mutable)                    /-> A'\n  |  src/bar.cc -> clang-format -|   |\n  |  src/bar.h --> clang-format -|   |\n  |  * --------------------------/   |\n  |                                  |\n  X (immutable)                      X\n\nThe revisions are now all correctly formatted according to the configuration.",
					Args: []Arg{
						{Name: "FILESETS", Description: "Fix only these paths", Variadic: true},
					},
					Flags: []Flag{
						{Name: "source", Description: "Fix files in the specified revision(s) and their descendants. If no revisions are specified, this defaults to the `revsets.fix` setting, or `reachable(@, mutable())` if it is not set", Value: "-s", RequiresInput: true, InputType: "REVSETS"},
						{Name: "include-unchanged-files", Description: "Fix unchanged files in addition to changed ones. If no paths are specified, all files in the repo will be fixed", Value: "--include-unchanged-files"},
						{Name: "all-lines", Description: "Format all lines instead of only modified lines.\n\nIf the formatter doesn't support formatting only modified lines, then this option has no effect since the formatter always formats all lines.", Value: "-a"},
					},
				},
				{
					Name:        "file",
					Description: "File operations",
					SubCmds: []SubCommand{
						{
							Summary: "Start tracking specified paths in the working copy", Name: "track",
							Description: "Start tracking specified paths in the working copy\n\nWithout arguments, all paths that are not ignored will be tracked.\n\nBy default, new files in the working copy are automatically tracked, so this command has no effect. You can configure which paths to automatically track by setting `snapshot.auto-track` (e.g. to `\"none()\"` or `\"glob:**/*.rs\"`). Files that don't match the pattern can be manually tracked using this command. The default pattern is `all()`.",
							Args: []Arg{
								{Name: "FILESETS", Description: "Paths to track", Variadic: true, Required: true},
							},
							Flags: []Flag{
								{Name: "include-ignored", Description: "Track paths even if they're ignored or too large\n\nBy default, `jj file track` will not track files that are ignored by .gitignore or exceed the maximum file size. This flag overrides those restrictions, explicitly tracking the specified paths.", Value: "--include-ignored"},
							},
						},
						{
							Summary: "Stop tracking specified paths in the working copy", Name: "untrack",
							Description: "Stop tracking specified paths in the working copy",
							Args: []Arg{
								{Name: "FILESETS", Description: "Paths to untrack. They must already be ignored.\n\nThe paths could be ignored via a .gitignore or .git/info/exclude (in colocated workspaces).", Variadic: true, Required: true},
							},
							Flags: []Flag{},
						},
						{
							Summary: "Sets or removes the executable bit for paths in the repo", Name: "chmod",
							Description: "Sets or removes the executable bit for paths in the repo\n\nUnlike the POSIX `chmod`, `jj file chmod` also works on Windows, on conflicted files, and on arbitrary revisions.",
							Args: []Arg{
								{Name: "MODE", Description: "Possible values: - `n`: Make a path non-executable (alias: normal) - `x`: Make a path executable (alias: executable)", Required: true},
								{Name: "FILESETS", Description: "Paths to change the executable bit for", Variadic: true, Required: true},
							},
							Flags: []Flag{
								{Name: "revision", Description: "The revision to update\n\nDefault value: `@`", Value: "-r", RequiresInput: true, InputType: "REVSET"},
							},
						},
					},
				},
			},
		},
		{
			Name: "Rewrite",
			Commands: []Command{
				{
					Name:        "squash",
					Description: "Move changes from a revision into another revision\n\nWithout any options, moves the changes from the working-copy revision to the parent revision.\n\nWith the `-r` option, moves the changes from the specified revision to the parent revision. Fails if there are several parent revisions (i.e., the given revision is a merge).\n\nWith the `--from` and/or `--into` options, moves changes from/to the given revisions. If either is left out, it defaults to the working-copy commit. For example, `jj squash --into @--` moves changes from the working-copy commit to the grandparent.\n\nIf, after moving changes out, the source revision is empty compared to its parent(s), and `--keep-emptied` is not set, it will be abandoned. Without `--interactive` or paths, the source revision will always be empty.\n\nIf the source was abandoned and both the source and destination had a non-empty description, you will be asked for the combined description. If either was empty, then the other one will be used.\n\nIf a working-copy commit gets abandoned, it will be given a new, empty commit. This is true in general; it is not specific to this command.\n\nThe name \"squash\" comes from the idea of combining (squashing) the changes from multiple revisions together.\n\nEXPERIMENTAL FEATURES\n\nAn alternative squashing UI is available via the `-o`, `-A`, and `-B` options. Using any of these options creates a new commit. They can be used together with one or more `--from` options (if no `--from` is specified, `--from @` is assumed).",
					Args: []Arg{
						{Name: "FILESETS", Description: "Move only changes to these paths (instead of all paths)", Variadic: true},
					},
					Flags: []Flag{
						{Name: "revision", Description: "Revision to squash into its parent (default: @). Incompatible with the experimental `-o`/`-A`/`-B` options", Value: "-r", RequiresInput: true, ConflictingFlags: []string{"-o", "-A", "-B", "-f", "-t"}, InputType: "REVSET"},
						{Name: "from", Description: "Revision(s) to squash from (default: @)", Value: "-f", RequiresInput: true, ConflictingFlags: []string{"-r"}, InputType: "REVSETS"},
						{Name: "into", Description: "Revision to squash into (default: @)", Value: "-t", Alias: "to", RequiresInput: true, ConflictingFlags: []string{"-r", "-o"}, InputType: "REVSET"},
						{Name: "onto", Description: "(Experimental) The revision(s) to use as parent for the new commit (can be repeated to create a merge commit)", Value: "-o", Alias: "destination", Alternates: []string{"-d"}, RequiresInput: true, ConflictingFlags: []string{"-r", "-A", "-B", "-t"}, InputType: "REVSETS"},
						{Name: "insert-after", Description: "(Experimental) The revision(s) to insert the new commit after (can be repeated to create a merge commit)", Value: "-A", Alias: "after", RequiresInput: true, ConflictingFlags: []string{"-r", "-o", "-t"}, InputType: "REVSETS"},
						{Name: "insert-before", Description: "(Experimental) The revision(s) to insert the new commit before (can be repeated to create a merge commit)", Value: "-B", Alias: "before", RequiresInput: true, ConflictingFlags: []string{"-r", "-o", "-t"}, InputType: "REVSETS"},
						{Name: "message", Description: "The description to use for squashed revision (don't open editor)", Value: "-m", RequiresInput: true, NeedsQuotes: true, ConflictingFlags: []string{"-u"}, InputType: "MESSAGE"},
						{Name: "use-destination-message", Description: "Use the description of the destination revision and discard the description(s) of the source revision(s)", Value: "-u", ConflictingFlags: []string{"-m"}},
						{Name: "keep-emptied", Description: "The source revision will not be abandoned", Value: "-k"},
						{Name: "interactive", Description: "Interactively choose which parts to squash", Value: "-i", Interactive: true},
						{Name: "editor", Description: "Open an editor to edit the change description\n\nForces an editor to open when using `--message` to allow the message to be edited afterwards.", Value: "--editor", Interactive: true},
						{Name: "tool", Description: "Specify diff editor to be used (implies --interactive)", Value: "--tool", RequiresInput: true, InputType: "TOOL", Interactive: true},
					},
				},
				{
					Name:        "split",
					Description: "Split a revision in two\n\nStarts a [diff editor] on the changes in the revision. Edit the right side of the diff until it has the content you want in the first commit. Once you close the editor, your revision will be split into two commits.\n\n[diff editor]: https://docs.jj-vcs.dev/latest/config/#editing-diffs\n\nBy default, the selected changes stay in the original commit, and the remaining changes go into a new child commit:\n\n  L                 L'\n  |                 |\n  K (split)   =>    K\" (remaining)\n  |                 |\n  J                 K' (selected)\n                    |\n                    J\n\nWith `--parallel/-p`, the two parts become sibling commits instead of parent and child:\n\n                    L'\n  L                / \\\n  |               K'  |  (selected)\n  K (split)  =>   |   K\" (remaining)\n  |                \\ /\n  J                 J\n\nWith `-o`, `-A`, or `-B`, the selected changes are extracted into a new commit at the specified location, while the remaining changes stay in place:\n\n  M                 M'\n  |                 |\n  L                 L'\n  |                 |\n  K (split)   =>    K' (remaining, stays here)\n  |                 |\n  J                 J'\n                    |\n                    K\" (selected, inserted before J with -B J)\n\nYou will be asked to enter change descriptions for the split commits.\n\nSplitting an empty commit is not supported because the same effect can be achieved with `jj new`.",
					Args: []Arg{
						{Name: "FILESETS", Description: "Files matching any of these filesets are put in the selected changes", Variadic: true},
					},
					Flags: []Flag{
						{Name: "revision", Description: "The revision to split\n\nDefault value: `@`", Value: "-r", RequiresInput: true, InputType: "REVSET"},
						{Name: "onto", Description: "The revision(s) to rebase the selected changes onto (can be repeated to create a merge commit)\n\nExtracts the selected changes into a new commit based on the given revision(s). The remaining changes stay in the original commit's location.", Value: "-o", Alias: "destination", Alternates: []string{"-d"}, RequiresInput: true, ConflictingFlags: []string{"-p", "-A", "-B"}, InputType: "REVSETS"},
						{Name: "insert-after", Description: "The revision(s) to insert after (can be repeated to create a merge commit)\n\nExtracts the selected changes into a new commit inserted after the given revision(s). The remaining changes stay in the original commit's location.", Value: "-A", Alias: "after", RequiresInput: true, ConflictingFlags: []string{"-o", "-p"}, InputType: "REVSETS"},
						{Name: "insert-before", Description: "The revision(s) to insert before (can be repeated to create a merge commit)\n\nExtracts the selected changes into a new commit inserted before the given revision(s). The remaining changes stay in the original commit's location.", Value: "-B", Alias: "before", RequiresInput: true, ConflictingFlags: []string{"-o", "-p"}, InputType: "REVSETS"},
						{Name: "message", Description: "The change description to use for the selected changes (don't open editor)\n\nSets the description for the revision containing the selected changes. The other revision will keep its original description, if any.", Value: "-m", RequiresInput: true, NeedsQuotes: true, InputType: "MESSAGE"},
						{Name: "interactive", Description: "Interactively choose which parts to split\n\nThis is the default if no filesets are provided.", Value: "-i", Interactive: true},
						{Name: "editor", Description: "Open an editor to edit the change description(s)\n\nForces an editor to open when using `--message` to allow the message to be edited afterward.", Value: "--editor", Interactive: true},
						{Name: "parallel", Description: "Split the revision into two parallel revisions instead of a parent and child", Value: "-p", ConflictingFlags: []string{"-o", "-A", "-B"}},
						{Name: "tool", Description: "Specify diff editor to be used (implies --interactive)", Value: "--tool", RequiresInput: true, InputType: "TOOL", Interactive: true},
					},
				},
				{
					Name:        "rebase",
					Description: "Move revisions to different parent(s)\n\nThis command moves revisions to different parent(s) while preserving the changes (diff) in the revisions.\n\nThere are three different ways of specifying which revisions to rebase:\n\n* `--source/-s` to rebase a revision and its descendants * `--branch/-b` to rebase a whole branch, relative to the destination * `--revisions/-r` to rebase the specified revisions without their descendants\n\nIf no option is specified, it defaults to `-b @`.\n\nThere are three different ways of specifying where the revisions should be rebased to:\n\n* `--onto/-o` to rebase the revisions onto the specified targets * `--insert-after/-A` to rebase the revisions onto the specified targets and to rebase the targets' descendants onto the rebased revisions * `--insert-before/-B` to rebase the revisions onto the specified targets' parents and to rebase the targets and their descendants onto the rebased revisions\n\nSee the sections below for details about the different ways of specifying which revisions to rebase where.\n\nIf a working-copy revision gets abandoned, it will be given a new, empty revision. This is true in general; it is not specific to this command.\n\n### Specifying which revisions to rebase\n\nWith `--source/-s`, the command rebases the specified revision and its descendants to the destination. For example, `jj rebase -s M -o O` would transform your history like this (letters followed by an apostrophe are post-rebase versions):\n\n  O           N'\n  |           |\n  | N         M'\n  | |         |\n  | M         O\n  | |    =>   |\n  | | L       | L\n  | |/        | |\n  | K         | K\n  |/          |/\n  J           J\n\nEach revision passed to `-s` will become a direct child of the destination, so if you instead run `jj rebase -s M -s N -o O` (or `jj rebase -s 'M|N' -o O`) in the example above, then N' would instead be a direct child of O.\n\nWith `--branch/-b`, the command rebases the whole \"branch\" containing the specified revision. A \"branch\" is the set of revisions that includes:\n\n* the specified revision and ancestors that are not also ancestors of the destination * all descendants of those revisions\n\nIn other words, `jj rebase -b X -o Y` rebases revisions in the revset `(Y..X)::` (which is equivalent to `jj rebase -s 'roots(Y..X)' -o Y` for a single root). For example, either `jj rebase -b L -o O` or `jj rebase -b M -o O` would transform your history like this (because `L` and `M` are on the same \"branch\", relative to the destination):\n\n  O           N'\n  |           |\n  | N         M'\n  | |         |\n  | M         | L'\n  | |    =>   |/\n  | | L       K'\n  | |/        |\n  | K         O\n  |/          |\n  J           J\n\nWith `--revisions/-r`, the command rebases only the specified revisions to the destination. Any \"hole\" left behind will be filled by rebasing descendants onto the specified revisions' parent(s). For example, `jj rebase -r K -o M` would transform your history like this:\n\n  M          K'\n  |          |\n  | L        M\n  | |   =>   |\n  | K        | L'\n  |/         |/\n  J          J\n\nMultiple revisions can be specified, and any dependencies (graph edges) within the set will be preserved. For example, `jj rebase -r 'K|N' -o O` would transform your history like this:\n\n  O           N'\n  |           |\n  | N         K'\n  | |         |\n  | M         O\n  | |    =>   |\n  | | L       | M'\n  | |/        |/\n  | K         | L'\n  |/          |/\n  J           J\n\n`jj rebase -s X` is similar to `jj rebase -r X::` and will behave the same if X is a single revision. However, if X is a set of multiple revisions, or if you passed multiple `-s` arguments, then `jj rebase -s` will make each of the specified revisions an immediate child of the destination, while `jj rebase -r` will preserve dependencies within the set.\n\nNote that you can create a merge revision by repeating the `-o` argument. For example, if you realize that revision L actually depends on revision M in order to work (in addition to its current parent K), you can run `jj rebase -s L -o K -o M`:\n\n  M          L'\n  |          |\\\n  | L        M |\n  | |   =>   | |\n  | K        | K\n  |/         |/\n  J          J\n\n### Specifying where to rebase the revisions\n\nWith `--onto/-o`, the command rebases the selected revisions onto the targets. Existing descendants of the targets will not be affected. See the section above for examples.\n\nWith `--insert-after/-A`, the selected revisions will be inserted after the targets. This is similar to `-o`, but if the targets have any existing descendants, then those will be rebased onto the rebased selected revisions.\n\nFor example, `jj rebase -r K -A L` will rewrite history like this:\n\n  N           N'\n  |           |\n  | M         | M'\n  |/          |/\n  L      =>   K'\n  |           |\n  | K         L\n  |/          |\n  J           J\n\nThe `-A` (and `-B`) argument can also be used for reordering revisions. For example, `jj rebase -r M -A J` will rewrite history like this:\n\n  M          L'\n  |          |\n  L          K'\n  |     =>   |\n  K          M'\n  |          |\n  J          J\n\nWith `--insert-before/-B`, the selected revisions will be inserted before the targets. This is achieved by rebasing the selected revisions onto the target revisions' parents, and then rebasing the target revisions and their descendants onto the rebased revisions.\n\nFor example, `jj rebase -r K -B L` will rewrite history like this:\n\n  N           N'\n  |           |\n  | M         | M'\n  |/          |/\n  L     =>    L'\n  |           |\n  | K         K'\n  |/          |\n  J           J\n\nThe `-A` and `-B` arguments can also be combined, which can be useful around merges. For example, you can use `jj rebase -r K -A J -B M` to create a new merge (but `jj rebase -r M -o L -o K` might be simpler in this particular case):\n\n  M           M'\n  |           |\\\n  L           L |\n  |     =>    | |\n  | K         | K'\n  |/          |/\n  J           J\n\nTo insert a commit inside an existing merge with `jj rebase -r O -A K -B M`:\n\n  O           N'\n  |           |\\\n  N           | M'\n  |\\          | |\\\n  | M         | O'|\n  | |    =>   |/ /\n  | L         | L\n  | |         | |\n  K |         K |\n  |/          |/\n  J           J",
					Flags: []Flag{
						{Name: "revision", Description: "Rebase the given revisions, rebasing descendants onto this revision's parent(s)\n\nUnlike `-s` or `-b`, you may `jj rebase -r` a revision `A` onto a descendant of `A`.\n\nIf none of `-b`, `-s`, or `-r` is provided, then the default is `-b @`.", Value: "-r", RequiresInput: true, ConflictingFlags: []string{"-s", "-b"}, InputType: "REVSETS"},
						{Name: "source", Description: "Rebase specified revision(s) together with their trees of descendants (can be repeated)\n\nEach specified revision will become a direct child of the destination revision(s), even if some of the source revisions are descendants of others.\n\nIf none of `-b`, `-s`, or `-r` is provided, then the default is `-b @`.", Value: "-s", RequiresInput: true, ConflictingFlags: []string{"-r", "-b"}, InputType: "REVSETS"},
						{Name: "branch", Description: "Rebase the whole branch relative to destination's ancestors (can be repeated)\n\n`jj rebase -b=br -o=dst` is equivalent to `jj rebase '-s=roots(dst..br)' -o=dst`.\n\nIf none of `-b`, `-s`, or `-r` is provided, then the default is `-b @`.", Value: "-b", RequiresInput: true, ConflictingFlags: []string{"-r", "-s"}, InputType: "REVSETS"},
						{Name: "onto", Description: "The revision(s) to rebase onto (can be repeated to create a merge commit)", Value: "-o", Alias: "destination", Alternates: []string{"-d"}, RequiresInput: true, ConflictingFlags: []string{"-A", "-B"}, InputType: "REVSETS"},
						{Name: "insert-after", Description: "The revision(s) to insert after (can be repeated to create a merge commit)", Value: "-A", Alias: "after", RequiresInput: true, ConflictingFlags: []string{"-o"}, InputType: "REVSETS"},
						{Name: "insert-before", Description: "The revision(s) to insert before (can be repeated to create a merge commit)", Value: "-B", Alias: "before", RequiresInput: true, ConflictingFlags: []string{"-o"}, InputType: "REVSETS"},
						{Name: "skip-emptied", Description: "If true, when rebasing would produce an empty commit, the commit is abandoned. It will not be abandoned if it was already empty before the rebase. Will never skip merge commits with multiple non-empty parents", Value: "--skip-emptied"},
						{Name: "keep-divergent", Description: "Keep divergent commits while rebasing\n\nWithout this flag, divergent commits are abandoned while rebasing if another commit with the same change ID is already present in the destination with identical changes.", Value: "--keep-divergent"},
						{Name: "simplify-parents", Description: "Simplify parents of rebased commits, like `jj simplify-parents`, while rebasing them. Any parents that are ancestors of other parents will be removed", Value: "--simplify-parents"},
					},
					RequiredFlagGroup: []string{"-o", "-A", "-B"},
					RequiredUsage:     "<--onto <REVSETS>|--insert-after <REVSETS>|--insert-before <REVSETS>>",
				},
				{
					Name:        "file",
					Description: "File operations",
					SubCmds: []SubCommand{
						{
							Summary: "Edit the contents of a file in a revision", Name: "edit",
							Description: "Edit the contents of a file in a revision\n\nThe file is opened with the contents from the given revision. After the editor exits, the file is saved back to the revision and descendants are rebased on top of the updated commit.\n\nIf the file does not yet exist in the revision, a new file will be created.\n\nIf the file is conflicted, the conflict markers are materialized in the editor. Editing the conflict markers can resolve the conflict.", Interactive: true,
							Args: []Arg{{Name: "FILE", Description: "The file to edit", Required: true}},
							Flags: []Flag{
								{Name: "revision", Description: "The revision to edit the file in\n\nDefault value: `@`", Value: "-r", RequiresInput: true, InputType: "REVSET"},
								{Name: "restore-descendants", Description: "Preserve the content (not the diff) when rebasing descendants", Value: "--restore-descendants"},
							},
						},
						{
							Summary: "Delete files from the given revision", Name: "delete",
							Description: "Delete files from the given revision\n\nRemoves all files matched by the given filesets from the specified revision. Descendants are rebased on top of the rewritten commit.",
							Args:        []Arg{{Name: "FILESETS", Description: "Files or directories to delete (filesets are accepted)", Variadic: true, Required: true}},
							Flags: []Flag{
								{Name: "revision", Description: "The revision to delete the files in\n\nDefault value: `@`", Value: "-r", RequiresInput: true, InputType: "REVSET"},
								{Name: "restore-descendants", Description: "Preserve the content (not the diff) when rebasing descendants", Value: "--restore-descendants"},
							},
						},
					},
				},
				{
					Name:        "diffedit",
					Description: "Touch up the content changes in a revision with a diff editor\n\nWith the `-r` option, starts a [diff editor] on the changes in the revision.\n\nWith the `--from` and/or `--to` options, starts a [diff editor] comparing the \"from\" revision to the \"to\" revision.\n\n[diff editor]: https://docs.jj-vcs.dev/latest/config/#editing-diffs\n\nEdit the right side of the diff until it looks the way you want. Once you close the editor, the revision specified with `-r` or `--to` will be updated. Unless `--restore-descendants` is used, descendants will be rebased on top as usual, which may result in conflicts.\n\nSee `jj restore` if you want to move entire files from one revision to another. For moving changes between revisions, see `jj squash -i`.",
					Interactive: true,
					Args: []Arg{
						{Name: "FILESETS", Description: "Edit only these paths (unmatched paths will remain unchanged)", Variadic: true},
					},
					Flags: []Flag{
						{Name: "revision", Description: "The revision to touch up\n\nDefaults to @ if neither --to nor --from are specified.", Value: "-r", RequiresInput: true, ConflictingFlags: []string{"-f", "-t"}, InputType: "REVSET"},
						{Name: "from", Description: "Show changes from this revision\n\nDefaults to @ if --to is specified.", Value: "-f", RequiresInput: true, ConflictingFlags: []string{"-r"}, InputType: "REVSET"},
						{Name: "to", Description: "Edit changes in this revision\n\nDefaults to @ if --from is specified.", Value: "-t", RequiresInput: true, ConflictingFlags: []string{"-r"}, InputType: "REVSET"},
						{Name: "restore-descendants", Description: "Preserve the content (not the diff) when rebasing descendants\n\nWhen rebasing a descendant on top of the rewritten revision, its diff compared to its parent(s) is normally preserved, i.e. the same way that descendants are always rebased. This flag makes it so the content/state is preserved instead of preserving the diff.", Value: "--restore-descendants"},
						{Name: "tool", Description: "Specify diff editor to be used", Value: "--tool", RequiresInput: true, InputType: "TOOL", Interactive: true},
					},
				},
				{
					Name:        "abandon",
					Description: "Abandon a revision\n\nAbandon a revision, rebasing descendants onto its parent(s). The behavior is similar to `jj restore --changes-in`; the difference is that `jj abandon` gives you a new change, while `jj restore` updates the existing change.\n\nIf a working-copy commit gets abandoned, it will be given a new, empty commit. This is true in general; it is not specific to this command.",
					Args: []Arg{
						{Name: "REVSETS", Description: "The revision(s) to abandon (default: @) [aliases: -r]", Variadic: true},
					},
					Flags: []Flag{
						{Name: "retain-bookmarks", Description: "Do not delete bookmarks pointing to the revisions to abandon\n\nBookmarks will be moved to the parent revisions instead.", Value: "--retain-bookmarks"},
						{Name: "restore-descendants", Description: "Do not modify the content of the children of the abandoned commits", Value: "--restore-descendants"},
					},
				},
				{
					Name:        "revert",
					Description: "Apply the reverse of the given revision(s)\n\nThe reverse of each of the given revisions is applied sequentially in reverse topological order at the given location.\n\nThe description of the new revisions can be customized with the `templates.revert_description` config variable.",
					Flags: []Flag{
						{Name: "revision", Description: "The revision(s) to apply the reverse of", Value: "-r", RequiresInput: true, Mandatory: true, InputType: "REVSETS"},
						{Name: "onto", Description: "The revision(s) to apply the reverse changes on top of", Value: "-o", Alias: "destination", Alternates: []string{"-d"}, RequiresInput: true, ConflictingFlags: []string{"-A", "-B"}, InputType: "REVSETS"},
						{Name: "insert-after", Description: "The revision(s) to insert the reverse changes after (can be repeated to create a merge commit)", Value: "-A", Alias: "after", RequiresInput: true, ConflictingFlags: []string{"-o"}, InputType: "REVSETS"},
						{Name: "insert-before", Description: "The revision(s) to insert the reverse changes before (can be repeated to create a merge commit)", Value: "-B", Alias: "before", RequiresInput: true, ConflictingFlags: []string{"-o"}, InputType: "REVSETS"},
					},
					RequiredFlagGroup: []string{"-o", "-A", "-B"},
					RequiredUsage:     "--revision <REVSETS> <--onto <REVSETS>|--insert-after <REVSETS>|--insert-before <REVSETS>>",
				},
				{
					Name:        "absorb",
					Description: "Move changes from a revision into the stack of mutable revisions\n\nThis command splits changes in the source revision and moves each change to the closest mutable ancestor where the corresponding lines were modified last. If the destination revision cannot be determined unambiguously, the change will be left in the source revision.\n\nWith the `--interactive` option, only the selected changes will be considered for absorption. This allows picking specific hunks to absorb (which may then be distributed across multiple ancestors). The `--tool` option can be used to select a different diff editor.\n\nThe source revision will be abandoned if all changes are absorbed into the destination revisions, and if the source revision has no description.\n\nThe modification made by `jj absorb` can be reviewed by `jj op show -p`.",
					Args: []Arg{
						{Name: "FILESETS", Description: "Move only changes to these paths (instead of all paths)", Variadic: true},
					},
					Flags: []Flag{
						{Name: "from", Description: "Source revision to absorb from\n\nDefault value: `@`", Value: "-f", RequiresInput: true, InputType: "REVSET"},
						{Name: "into", Description: "Destination revisions to absorb into\n\nOnly ancestors of the source revision will be considered.\n\nDefault value: `mutable()`", Value: "-t", Alias: "to", RequiresInput: true, InputType: "REVSETS"},
						{Name: "interactive", Description: "Interactively choose which parts to absorb", Value: "-i", Interactive: true},
						{Name: "tool", Description: "Specify diff editor to be used (implies --interactive)", Value: "--tool", RequiresInput: true, InputType: "TOOL", Interactive: true},
					},
				},
				{
					Name:        "arrange",
					Description: "Interactively arrange the commit graph",
					Interactive: true,
					Args: []Arg{
						{Name: "REVSETS", Description: "The revisions to arrange [aliases: -r]\n\nIf no revisions are specified, this defaults to the `revsets.arrange` setting.", Variadic: true},
					},
					Flags: []Flag{},
				},
				{
					Name:        "duplicate",
					Description: "Create new changes with the same content as existing ones\n\nWhen none of the `--onto`, `--insert-after`, or `--insert-before` arguments are provided, commits will be duplicated onto their existing parents or onto other newly duplicated commits.\n\nWhen any of the `--onto`, `--insert-after`, or `--insert-before` arguments are provided, the roots of the specified commits will be duplicated onto the destination indicated by the arguments. Other specified commits will be duplicated onto these newly duplicated commits. If the `--insert-after` or `--insert-before` arguments are provided, the new children indicated by the arguments will be rebased onto the heads of the specified commits.\n\nBy default, the duplicated commits retain the descriptions of the originals. This can be customized with the `templates.duplicate_description` setting.",
					Args: []Arg{
						{Name: "REVSETS", Description: "The revision(s) to duplicate (default: @) [aliases: -r]", Variadic: true},
					},
					Flags: []Flag{
						{Name: "onto", Description: "The revision(s) to duplicate onto (can be repeated to create a merge commit)", Value: "-o", Alias: "destination", Alternates: []string{"-d"}, RequiresInput: true, ConflictingFlags: []string{"-A", "-B"}, InputType: "REVSETS"},
						{Name: "insert-after", Description: "The revision(s) to insert after (can be repeated to create a merge commit)", Value: "-A", Alias: "after", RequiresInput: true, ConflictingFlags: []string{"-o"}, InputType: "REVSETS"},
						{Name: "insert-before", Description: "The revision(s) to insert before (can be repeated to create a merge commit)", Value: "-B", Alias: "before", RequiresInput: true, ConflictingFlags: []string{"-o"}, InputType: "REVSETS"},
					},
				},
				{
					Name:        "parallelize",
					Description: "Parallelize revisions by making them siblings\n\nRunning `jj parallelize 1::2` will transform the history like this:\n\n  3\n  |             3\n  2            / \\\n  |    ->     1   2\n  1            \\ /\n  |             0\n  0\n\nThe command effectively says \"these revisions are actually independent\", meaning that they should no longer be ancestors/descendants of each other. However, revisions outside the set that were previously ancestors of a revision in the set will remain ancestors of it. For example, revision 0 above remains an ancestor of both 1 and 2. Similarly, revisions outside the set that were previously descendants of a revision in the set will remain descendants of it. For example, revision 3 above remains a descendant of both 1 and 2.\n\nTherefore, `jj parallelize '1 | 3'` is a no-op. That's because 2, which is not in the target set, was a descendant of 1 before, so it remains a descendant, and it was an ancestor of 3 before, so it remains an ancestor.",
					Args: []Arg{
						{Name: "REVSETS", Description: "The revisions to parallelize [aliases: -r]", Variadic: true},
					},
					Flags: []Flag{},
				},
				{
					Name:        "converge",
					Description: "Converge divergent changes\n\nAttempts to resolve divergence by replacing two or more visible revisions for a given change with a single revision. `jj converge` evaluates the revset(s) given by the `--revisions` arg (or the `revsets.converge` setting if none are specified) and groups the resulting revisions by change ID. Change IDs with more than one revision are divergent.\n\nIf there is no divergence it returns successfully. If there is more than one divergent change it prompts the user to choose one. The command then applies heuristics to try to automatically come up with a good solution (i.e. a new revision) that replaces the divergent revisions. If the heuristics are inconclusive `jj converge` falls back to prompting the user. Use `--no-interactive` to print a warning instead of prompting the user.\n\nThe user may be prompted for any of the following: to merge revision descriptions, to choose parents for the solution, and/or (very rarely) to choose a revision author.\n\nWhen a solution is found, the new revision replaces the divergent revisions of the specific change ID (but only those matching the revsets; if there are other visible revisions for the same change ID outside the revset, those will remain and you will still have divergence, though it will be reduced). Descendants of the divergent revisions are rebased onto the solution, and local bookmarks pointing to any divergent revision are updated to point to the solution.\n\nNote that there may be file conflicts in the solution whether or not there were conflicts to begin with.\n\nThe modifications made by `jj converge` can be reviewed by `jj op show -p`. You can inspect the change evolution with `jj evolog`. If not satisfied with the result you can run `jj undo`.",
					Flags: []Flag{
						{Name: "revision", Description: "The search space to look for divergent revisions\n\nIf no revisions are specified, this defaults to the `revsets.converge` setting.", Value: "-r", RequiresInput: true, InputType: "REVSETS"},
						{Name: "no-interactive", Description: "Do not prompt the user for help resolving divergence\n\nIf the command cannot solve divergence automatically it will print a warning and exit without making any changes (divergence will still be present).", Value: "--no-interactive"},
					},
				},
				{
					Name:        "simplify-parents",
					Description: "Simplify parent edges for the specified revision(s).\n\nRemoves all parents of each of the specified revisions that are also indirect ancestors of the same revisions through other parents. This has no effect on any revision's contents, including the working copy.\n\nIn other words, for all (A, B, C) where A has (B, C) as parents and C is an ancestor of B, A will be rewritten to have only B as a parent instead of B+C.",
					Flags: []Flag{
						{Name: "revision", Description: "Simplify specified revision(s) (can be repeated)\n\nIf both `--source` and `--revisions` are not provided, this defaults to the `revsets.simplify-parents` setting, or `reachable(@, mutable())` if it is not set.", Value: "-r", RequiresInput: true, InputType: "REVSETS"},
						{Name: "source", Description: "Simplify specified revision(s) together with their trees of descendants (can be repeated)", Value: "-s", RequiresInput: true, InputType: "REVSETS"},
					},
				},
				{
					Name:        "metaedit",
					Description: "Modify the metadata of a revision without changing its content\n\nWhenever any metadata is updated, the committer name, email, and timestamp are also updated for all rebased commits. The name and email may come from the `JJ_USER` and `JJ_EMAIL` environment variables, as well as by passing `--config user.name` and `--config user.email`.",
					Args: []Arg{
						{Name: "REVSETS", Description: "The revision(s) to modify (default: @) [aliases: -r]", Variadic: true},
					},
					Flags: []Flag{
						{Name: "message", Description: "Update the change description\n\nThis updates the change description, without opening the editor.\n\nUse `jj describe` if you want to use an editor.", Value: "-m", RequiresInput: true, NeedsQuotes: true, InputType: "MESSAGE"},
						{Name: "update-change-id", Description: "Generate a new change-id\n\nThis generates a new change-id for the revision.", Value: "--update-change-id"},
						{Name: "update-author", Description: "Update the author to the configured user\n\nThis updates the author name and email. The author timestamp is not modified – use --update-author-timestamp to update the author timestamp.\n\nYou can use it in combination with the JJ_USER and JJ_EMAIL environment variables to set a different author:\n\n$ JJ_USER='Foo Bar' JJ_EMAIL=foo@bar.com jj metaedit --update-author", Value: "--update-author", ConflictingFlags: []string{"--author"}},
						{Name: "update-author-timestamp", Description: "Update the author timestamp\n\nThis updates the author date to the current time, without modifying the author.", Value: "--update-author-timestamp", ConflictingFlags: []string{"--author-timestamp"}},
						{Name: "author", Description: "Set author to the provided string\n\nThis changes author name and email while retaining author timestamp for non-discardable commits.", Value: "--author", RequiresInput: true, NeedsQuotes: true, ConflictingFlags: []string{"--update-author"}, InputType: "AUTHOR"},
						{Name: "author-timestamp", Description: "Set the author date to the given date\n\nThe date can either be human readable ([RFC2822], eg 'Sun, 23 Jan 2000 01:23:45 PST') or a time stamp ([RFC3339], eg '2000-01-23T01:23:45-08:00').\n\n[RFC2822]: https://datatracker.ietf.org/doc/html/rfc2822\n\n[RFC3339]: https://datatracker.ietf.org/doc/html/rfc3339", Value: "--author-timestamp", RequiresInput: true, ConflictingFlags: []string{"--update-author-timestamp"}, InputType: "AUTHOR_TIMESTAMP"},
						{Name: "force-rewrite", Description: "Rewrite the commit, even if no other metadata changed\n\nThis updates the committer timestamp to the current time, as well as the committer name and email.\n\nEven if this option is not passed, the committer name, email, and timestamp will be updated if other metadata is updated. This option just forces every commit to be rewritten whether or not there are other changes.\n\nYou can use it in combination with the `JJ_USER` and `JJ_EMAIL` environment variables to set a different committer:\n\n$ JJ_USER='Foo Bar' JJ_EMAIL=foo@bar.com jj metaedit --force-rewrite", Value: "--force-rewrite"},
					},
				},
			},
		},
		{
			Name: "Sync",
			Commands: []Command{
				{
					Name:        "git",
					Description: "Commands for working with Git remotes and the underlying Git repo\n\nSee this [comparison], including a [table of commands].\n\n[comparison]: https://docs.jj-vcs.dev/latest/git-comparison/.\n\n[table of commands]: https://docs.jj-vcs.dev/latest/git-command-table",
					SubCmds: []SubCommand{
						{
							Summary: "Fetch from a Git remote", Name: "fetch",
							Description: "Fetch from a Git remote\n\nIf no remotes are specified, fetches the remotes specified by the `git.fetch` setting. If that is not configured and there are multiple remotes, the remote named \"origin\" will be used.\n\nIf no branches nor tags are specified, fetches bookmarks and tags specified by the `remotes.<name>.fetch-bookmarks`/`fetch-tags` settings. If `remotes.<name>.fetch-bookmarks` is not configured, the default fetch refspecs for the selected remotes are read from the Git configuration.\n\nCommits that are no longer reachable from any branch on the remote will be considered abandoned by the remote, and will be abandoned in the local repo to match the remote. Set `git.abandon-unreachable-commits` to `false` to disable this behavior.\n\nIf a working-copy commit gets abandoned, it will be given a new, empty commit. This is true in general; it is not specific to this command.",
							Flags: []Flag{
								{Name: "remote", Description: "The remote to fetch from (only named remotes are supported, can be repeated)\n\nBy default, the specified pattern matches remote names with glob syntax, e.g. `--remote '*'`. You can also use other [string pattern syntax].\n\n[string pattern syntax]: https://docs.jj-vcs.dev/latest/revsets/#string-patterns", Value: "--remote", RequiresInput: true, ConflictingFlags: []string{"--all-remotes"}, InputType: "REMOTE"},
								{Name: "all-remotes", Description: "Fetch from all remotes", Value: "--all-remotes", ConflictingFlags: []string{"--remote"}},
								{Name: "branch", Description: "Name of the branch to fetch (can be repeated)\n\nBy default, the specified pattern matches branch names with glob syntax, but only `*` is expanded. Other wildcard characters such as `?` are *not* supported. Patterns can be repeated or combined with [logical operators] to specify multiple branches, but only union and negative intersection are supported.\n\nExamples: `push-*`, `(push-* | foo/*) ~ foo/unwanted`\n\n[logical operators]: https://docs.jj-vcs.dev/latest/revsets/#string-patterns", Value: "-b", RequiresInput: true, InputType: "BRANCH"},
								{Name: "tag", Description: "Fetch only some of the tags (can be repeated)\n\nBy default, the specified pattern matches tag names with glob syntax, but only `*` is expanded. Other wildcard characters such as `?` are *not* supported. Patterns can be repeated or combined with [logical operators] to specify multiple tags, but only union and negative intersection are supported.\n\n[logical operators]: https://docs.jj-vcs.dev/latest/revsets/#string-patterns", Value: "-t", RequiresInput: true, InputType: "TAG"},
								{Name: "tracked", Description: "Fetch only tracked bookmarks and tags\n\nThis fetches only bookmarks and tags that are already tracked from the specified remote(s).", Value: "--tracked", ConflictingFlags: []string{"-b", "-t"}},
							},
						},
						{
							Summary: "Push to a Git remote", Name: "push",
							Description: "Push to a Git remote\n\nBy default, pushes tracking bookmarks and tags pointing to `remote_bookmarks(remote=<remote>)..@`. The default can be configured via `revsets.git-push`. Use `--bookmark`/`--tag` to push specific bookmarks or tags. Use `--all` to push all bookmarks and tags. Use `--change` to generate bookmark names based on the change IDs of specific commits.\n\nWhen pushing a bookmark or tag, the command pushes all commits in the range from the remote's current position up to and including its target commit. Any descendant commits beyond the reference are not pushed.\n\nIf the local reference has changed from the last fetch, push will update the remote reference to the new position after passing safety checks. This is similar to `git push --force-with-lease` - the remote is updated only if its current state matches what Jujutsu last fetched.\n\nUnlike in Git, the remote to push to is not derived from the tracked remote bookmarks. Use `--remote` to select the remote Git repository by name. There is no option to push to multiple remotes.\n\nBefore the command actually moves, creates, or deletes a remote bookmark, it makes several [safety checks]. If there is a problem, you may need to run `jj git fetch --remote <remote name>` and/or resolve some [bookmark conflicts].\n\n[safety checks]: https://docs.jj-vcs.dev/latest/bookmarks/#pushing-bookmarks-safety-checks\n\n[bookmark conflicts]: https://docs.jj-vcs.dev/latest/bookmarks/#conflicts",
							Flags: []Flag{
								{Name: "bookmark", Description: "Push only this bookmark, or bookmarks matching a pattern (can be repeated)\n\nIf a bookmark isn't tracking anything yet, the remote bookmark will be tracked automatically.\n\nBy default, the specified pattern matches bookmark names with glob syntax. You can also use other [string pattern syntax].\n\n[string pattern syntax]: https://docs.jj-vcs.dev/latest/revsets/#string-patterns", Value: "-b", RequiresInput: true, InputType: "BOOKMARK"},
								{Name: "tag", Description: "Push only this tag, or tags matching a pattern (can be repeated)\n\nIf a tag isn't tracking anything yet, the remote tag will be tracked automatically.\n\nBy default, the specified pattern matches tag names with glob syntax. You can also use other [string pattern syntax].\n\n[string pattern syntax]: https://docs.jj-vcs.dev/latest/revsets/#string-patterns", Value: "-t", RequiresInput: true, InputType: "TAG"},
								{Name: "revision", Description: "Push bookmarks and tags pointing to these commits (can be repeated)", Value: "-r", RequiresInput: true, InputType: "REVSETS"},
								{Name: "remote", Description: "The remote(s) to push to (can be repeated)\n\nThis defaults to the `git.push` setting. If that is not configured, and if there are multiple remotes, the remote named \"origin\" will be used.\n\nBy default, the specified pattern matches remote names with glob syntax, e.g., `--remote '*'`. You can also use other [string pattern syntax].\n\n[string pattern syntax]: https://docs.jj-vcs.dev/latest/revsets/#string-patterns", Value: "--remote", RequiresInput: true, InputType: "REMOTE"},
								{Name: "all", Description: "Push all bookmarks and tags (including new ones)", Value: "--all", ConflictingFlags: []string{"-b", "-t", "-r", "-c", "--named", "--tracked"}},
								{Name: "tracked", Description: "Push all tracked bookmarks and tags\n\nThis usually means that the bookmark or tag was already pushed to or fetched from the [relevant remote].\n\n[relevant remote]: https://docs.jj-vcs.dev/latest/bookmarks#remotes-and-tracked-bookmarks", Value: "--tracked", ConflictingFlags: []string{"-b", "-t", "-r", "-c", "--named"}},
								{Name: "deleted", Description: "Push all deleted bookmarks and tags\n\nOnly tracked bookmarks and tags can be successfully deleted on the remote. A warning will be printed if any untracked bookmarks or tags on the remote correspond to missing local bookmarks or tags.", Value: "--deleted", ConflictingFlags: []string{"-b", "-t", "-r", "-c", "--named"}},
								{Name: "change", Description: "Push this commit by creating a bookmark (can be repeated)\n\nThe created bookmark will be tracked automatically. Use the `templates.git_push_bookmark` setting to customize the generated bookmark name. The default is `\"push-\" ++ change_id.short()`.", Value: "-c", RequiresInput: true, InputType: "REVSETS"},
								{Name: "named", Description: "Specify a new bookmark name and a revision to push under that name, e.g. '--named myfeature=@'\n\nAutomatically tracks the bookmark if it is new.", Value: "--named", RequiresInput: true},
								{Name: "dry-run", Description: "Only display what will change on the remote", Value: "--dry-run"},
								{Name: "allow-empty-description", Description: "Allow pushing commits with empty descriptions", Value: "--allow-empty-description"},
								{Name: "allow-private", Description: "Allow pushing commits that are private\n\nThe set of private commits can be configured by the `git.private-commits` setting. The default is `none()`, meaning all commits are eligible to be pushed.", Value: "--allow-private"},
								{Name: "allow-conflicts", Description: "Allow pushing commits that contain conflicts", Value: "--allow-conflicts"},
								{Name: "option", Description: "Git push options", Value: "-o", RequiresInput: true, InputType: "OPTION"},
							},
						},
						{
							Summary: "Update repo with changes made in the underlying Git repo", Name: "import",
							Description: "Update repo with changes made in the underlying Git repo\n\nCommits that are no longer reachable from any branch in the Git repo will be considered abandoned in the Git repo, and will be abandoned in the jj repo to match the Git repo. Set `git.abandon-unreachable-commits` to `false` to disable this behavior.\n\nIf a working-copy commit gets abandoned, it will be given a new, empty commit. This is true in general; it is not specific to this command.\n\nBy default, this command does nothing in colocated workspaces because the import happens automatically. Use `--ignore-working-copy` to forcibly import changes.",
							Flags:       []Flag{},
						},
						{
							Summary: "Update the underlying Git repo with changes made in the repo", Name: "export",
							Description: "Update the underlying Git repo with changes made in the repo\n\nBy default, this command does nothing in colocated workspaces because the export happens automatically. Use `--ignore-working-copy` to forcibly export changes.",
							Flags:       []Flag{},
						},
					},
				},
				{
					Name:        "git remote",
					Description: "Manage Git remotes\n\nThe Git repo will be a bare git repo stored inside the `.jj/` directory.",
					SubCmds: []SubCommand{
						{
							Summary: "List Git remotes", Name: "list",
							Description: "List Git remotes",
							Flags:       []Flag{},
						},
						{
							Summary: "Add a Git remote", Name: "add",
							Description: "Add a Git remote",
							Args: []Arg{
								{Name: "REMOTE", Description: "The remote's name", Required: true},
								{Name: "URL", Description: "The remote's URL or path\n\nLocal path will be resolved to absolute form.", Required: true},
							},
							Flags: []Flag{
								{Name: "push-url", Description: "The URL used for push\n\nLocal path will be resolved to absolute form", Value: "--push-url", RequiresInput: true, InputType: "PUSH_URL"},
							},
						},
						{
							Summary: "Remove a Git remote and forget its bookmarks", Name: "remove",
							Description: "Remove a Git remote and forget its bookmarks",
							Args: []Arg{
								{Name: "REMOTE", Description: "The remote's name", Required: true},
							},
							Flags: []Flag{},
						},
						{
							Summary: "Rename a Git remote", Name: "rename",
							Description: "Rename a Git remote",
							Args: []Arg{
								{Name: "OLD", Description: "The name of an existing remote", Required: true},
								{Name: "NEW", Description: "The desired name for `old`", Required: true},
							},
							Flags: []Flag{},
						},
						{
							Summary: "Set the URL of a Git remote", Name: "set-url",
							Description: "Set the URL of a Git remote",
							Args: []Arg{
								{Name: "REMOTE", Description: "The remote's name", Required: true},
								{Name: "URL", Description: "The URL or path to fetch from\n\nThis is a short form, equivalent to using the explicit --fetch.\n\nLocal path will be resolved to absolute form."},
							},
							Flags: []Flag{
								{Name: "push", Description: "The URL or path to push to\n\nLocal path will be resolved to absolute form.", Value: "--push", RequiresInput: true, InputType: "PUSH"},
								{Name: "fetch", Description: "The URL or path to fetch from\n\nLocal path will be resolved to absolute form.", Value: "--fetch", RequiresInput: true, InputType: "FETCH"},
							},
						},
					},
				},
				{
					Name:        "bookmark",
					Alias:       "b",
					Description: "Manage bookmarks [default alias: b]\n\nSee [`jj help -k bookmarks`][bookmarks] for more information.\n\n[bookmarks]: https://docs.jj-vcs.dev/latest/bookmarks",
					SubCmds: []SubCommand{
						{
							Summary: "List bookmarks and their targets", Name: "list",
							Alias:       "l",
							Description: "List bookmarks and their targets\n\nBy default, a tracked remote bookmark will be included only if its target is different from the local target. An untracked remote bookmark won't be listed. For a conflicted bookmark (both local and remote), old target revisions are preceded by a \"-\" and new target revisions are preceded by a \"+\".\n\nSee [`jj help -k bookmarks`][bookmarks] for more information.\n\n[bookmarks]: https://docs.jj-vcs.dev/latest/bookmarks",
							Args: []Arg{
								{Name: "NAMES", Description: "Show bookmarks whose local name matches\n\nBy default, the specified pattern matches bookmark names with glob syntax. You can also use other [string pattern syntax].\n\n[string pattern syntax]: https://docs.jj-vcs.dev/latest/revsets/#string-patterns", Variadic: true},
							},
							Flags: []Flag{
								{Name: "all-remotes", Description: "Show all tracked and untracked remote bookmarks including the ones whose targets are synchronized with the local bookmarks", Value: "-a", ConflictingFlags: []string{"--remote", "-t", "-c"}},
								{Name: "remote", Description: "Show all tracked and untracked remote bookmarks belonging to this remote\n\nCan be combined with `--tracked` or `--conflicted` to filter the bookmarks shown (can be repeated.)\n\nBy default, the specified pattern matches remote names with glob syntax. You can also use other [string pattern syntax].\n\n[string pattern syntax]: https://docs.jj-vcs.dev/latest/revsets/#string-patterns", Value: "--remote", RequiresInput: true, ConflictingFlags: []string{"-a"}, InputType: "REMOTE"},
								{Name: "tracked", Description: "Show tracked remote bookmarks only\n\nThis omits local Git-tracking bookmarks by default.", Value: "-t", ConflictingFlags: []string{"-a"}},
								{Name: "conflicted", Description: "Show conflicted bookmarks only", Value: "-c", ConflictingFlags: []string{"-a"}},
								{Name: "revision", Description: "Show bookmarks whose local targets are in the given revisions\n\nNote that `-r deleted_bookmark` will not work since `deleted_bookmark` wouldn't have a local target.", Value: "-r", RequiresInput: true, InputType: "REVSETS"},
								{Name: "template", Description: "Render each bookmark using the given template\n\nAll 0-argument methods of the [`CommitRef` type][CommitRef] are available as keywords in the template expression. See [`jj help -k templates`][templates] for more information.\n\nThe default template can be set by the `templates.bookmark_list` setting.\n\n[CommitRef]: https://docs.jj-vcs.dev/latest/templates/#commitref-type\n\n[templates]: https://docs.jj-vcs.dev/latest/templates/", Value: "-T", RequiresInput: true, InputType: "TEMPLATE"},
								{Name: "sort", Description: "Sort bookmarks based on the given key (or multiple keys)\n\nSuffix the key with `-` to sort in descending order of the value (e.g. `--sort name-`). Note that when using multiple keys, the first key is the most significant.\n\nThis defaults to the `ui.bookmark-list-sort-keys` setting.\n\nPossible values: `name`, `name-`, `author-name`, `author-name-`, `author-email`, `author-email-`, `author-date`, `author-date-`, `committer-name`, `committer-name-`, `committer-email`, `committer-email-`, `committer-date`, `committer-date-`", Value: "--sort", RequiresInput: true, InputType: "SORT_KEY"},
							},
						},
						{
							Summary: "Advance the closest bookmarks to a target revision", Name: "advance",
							Alias:       "a",
							Description: "Advance the closest bookmarks to a target revision\n\nThe target `--to` defaults to `revsets.bookmark-advance-to` (which defaults to `@`).\n\nThe bookmarks to advance are determined by `revsets.bookmark-advance-from` (which defaults to `heads(::to & bookmarks())`).\n\nNote that the from revset has access to `to`.\n\nPositional bookmark name arguments can target specific bookmarks to advance to the target, in this case the default from revset is ignored.\n\nExample:\n\n`jj bookmark advance --to x` - Does the equivalent of `jj bookmark move --from 'heads(::x & bookmarks())' --to x`.",
							Args: []Arg{
								{Name: "NAMES", Description: "Move bookmarks matching the given name patterns\n\nBy default, the specified pattern matches bookmark names with glob syntax. You can also use other [string pattern syntax].\n\n[string pattern syntax]: https://docs.jj-vcs.dev/latest/revsets/#string-patterns", Variadic: true},
							},
							Flags: []Flag{
								{Name: "to", Description: "Move bookmarks to this revision\n\nDefaults to `revsets.bookmark-advance-to`.", Value: "-t", RequiresInput: true, InputType: "REVSET"},
							},
						},
						{
							Summary: "Move existing bookmarks to target revision", Name: "move",
							Alias:       "m",
							Description: "Move existing bookmarks to target revision\n\nUnlike `jj bookmark set`, this command cannot create new bookmarks.\n\nIf bookmark names are given, the specified bookmarks will be updated to point to the target revision.\n\nIf `--from` options are given, bookmarks currently pointing to the specified revisions will be updated. The bookmarks can also be filtered by names.",
							Args: []Arg{
								{Name: "NAMES", Description: "Move bookmarks matching the given name patterns\n\nBy default, the specified pattern matches bookmark names with glob syntax. You can also use other [string pattern syntax].\n\n[string pattern syntax]: https://docs.jj-vcs.dev/latest/revsets/#string-patterns", Variadic: true},
							},
							Flags: []Flag{
								{Name: "from", Description: "Move bookmarks from the given revisions", Value: "-f", RequiresInput: true, InputType: "REVSETS"},
								{Name: "to", Description: "Move bookmarks to this revision\n\nDefault value: `@`", Value: "-t", RequiresInput: true, InputType: "REVSET"},
								{Name: "allow-backwards", Description: "Allow moving bookmarks backwards or sideways", Value: "-B"},
							},
						},
						{
							Summary: "Create a new bookmark, or update an existing one by name", Name: "set",
							Alias:       "s",
							Description: "Create a new bookmark, or update an existing one by name\n\nIf you want to move bookmarks based on their current location rather than by name, use `jj bookmark move --from <REVSETS>`.",
							Args: []Arg{
								{Name: "NAMES", Description: "The bookmarks to update", Variadic: true, Required: true},
							},
							Flags: []Flag{
								{Name: "revision", Description: "The bookmark's target revision\n\nDefault value: `@`", Value: "-r", Alias: "to", RequiresInput: true, InputType: "REVSET"},
								{Name: "allow-backwards", Description: "Allow moving the bookmark backwards or sideways", Value: "-B"},
							},
						},
						{
							Summary: "Create a new bookmark", Name: "create",
							Alias:       "c",
							Description: "Create a new bookmark",
							Args: []Arg{
								{Name: "NAMES", Description: "The bookmarks to create", Variadic: true, Required: true},
							},
							Flags: []Flag{
								{Name: "revision", Description: "The bookmark's target revision\n\nDefault value: `@`", Value: "-r", Alias: "to", RequiresInput: true, InputType: "REVSET"},
							},
						},
						{
							Summary: "Rename `old` bookmark name to `new` bookmark name", Name: "rename",
							Alias:       "r",
							Description: "Rename `old` bookmark name to `new` bookmark name\n\nThe new bookmark name points at the same commit as the old bookmark name.",
							Args: []Arg{
								{Name: "OLD", Description: "The old name of the bookmark", Required: true},
								{Name: "NEW", Description: "The new name of the bookmark", Required: true},
							},
							Flags: []Flag{
								{Name: "overwrite-existing", Description: "Allow renaming even if the new bookmark name already exists", Value: "--overwrite-existing"},
							},
						},
						{
							Summary: "Start tracking given remote bookmarks", Name: "track",
							Alias:       "t",
							Description: "Start tracking given remote bookmarks\n\nA tracked remote bookmark will be imported as a local bookmark of the same name. Changes to it will propagate to the existing local bookmark on future pulls.",
							Args: []Arg{
								{Name: "BOOKMARK[@REMOTE]", Description: "Bookmark name patterns or remote bookmark symbols to track\n\n`BOOKMARK` matches bookmark names using glob syntax by default. You can also use other [string pattern syntax].\n\n`BOOKMARK@REMOTE` resolves to a remote bookmark exactly.\n\n[string pattern syntax]: https://docs.jj-vcs.dev/latest/revsets/#string-patterns", Variadic: true, Required: true},
							},
							Flags: []Flag{
								{Name: "remote", Description: "Remote names to track\n\nBy default, the specified pattern matches remote names with glob syntax. You can also use other [string pattern syntax].\n\nIf no remote names are given, all remote bookmarks matching the bookmark names will be tracked.\n\n[string pattern syntax]: https://docs.jj-vcs.dev/latest/revsets/#string-patterns", Value: "--remote", RequiresInput: true, InputType: "REMOTE"},
							},
						},
						{
							Summary: "Stop tracking given remote bookmarks", Name: "untrack",
							Description: "Stop tracking given remote bookmarks\n\nAn untracked remote bookmark is just a pointer to the last-fetched remote bookmark. It won't be imported as a local bookmark on future pulls.\n\nIf you want to forget a local bookmark while also untracking the corresponding remote bookmarks, use `jj bookmark forget` instead.",
							Args: []Arg{
								{Name: "BOOKMARK[@REMOTE]", Description: "Bookmark name patterns or remote bookmark symbols to untrack\n\n`BOOKMARK` matches bookmark names using glob syntax by default. You can also use other [string pattern syntax].\n\n`BOOKMARK@REMOTE` resolves to a remote bookmark exactly.\n\n[string pattern syntax]: https://docs.jj-vcs.dev/latest/revsets/#string-patterns", Variadic: true, Required: true},
							},
							Flags: []Flag{
								{Name: "remote", Description: "Remote names to untrack\n\nBy default, the specified pattern matches remote names with glob syntax. You can also use other [string pattern syntax].\n\nIf no remote names are given, all remote bookmarks matching the bookmark names will be untracked.\n\n[string pattern syntax]: https://docs.jj-vcs.dev/latest/revsets/#string-patterns", Value: "--remote", RequiresInput: true, InputType: "REMOTE"},
							},
						},
						{
							Summary: "Forget a bookmark without marking it as a deletion to be pushed", Name: "forget",
							Alias:       "f",
							Description: "Forget a bookmark without marking it as a deletion to be pushed\n\nIf a local bookmark is forgotten, any corresponding remote bookmarks will become untracked to ensure that the forgotten bookmark will not impact remotes on future pushes.",
							Args: []Arg{
								{Name: "NAMES", Description: "The bookmarks to forget\n\nBy default, the specified pattern matches bookmark names with glob syntax. You can also use other [string pattern syntax].\n\n[string pattern syntax]: https://docs.jj-vcs.dev/latest/revsets/#string-patterns", Variadic: true, Required: true},
							},
							Flags: []Flag{
								{Name: "include-remotes", Description: "When forgetting a local bookmark, also forget any corresponding remote bookmarks\n\nA forgotten remote bookmark will not impact remotes on future pushes. It will be recreated on future fetches if it still exists on the remote. If there is a corresponding Git-tracking remote bookmark, it will also be forgotten.", Value: "--include-remotes"},
							},
						},
						{
							Summary: "Delete an existing bookmark and propagate the deletion to remotes on the next push", Name: "delete",
							Alias:       "d",
							Description: "Delete an existing bookmark and propagate the deletion to remotes on the next push\n\nRevisions referred to by the deleted bookmarks are not abandoned. To delete revisions as well as bookmarks, use `jj abandon`. For example, `jj abandon main..<bookmark>` will abandon revisions belonging to the `<bookmark>` branch (relative to the `main` branch.)\n\nIf you don't want the deletion of the local bookmark to propagate to any tracked remote bookmarks, use `jj bookmark forget` instead.",
							Args: []Arg{
								{Name: "NAMES", Description: "The bookmarks to delete\n\nBy default, the specified pattern matches bookmark names with glob syntax. You can also use other [string pattern syntax].\n\n[string pattern syntax]: https://docs.jj-vcs.dev/latest/revsets/#string-patterns", Variadic: true, Required: true},
							},
							Flags: []Flag{},
						},
					},
				},
				{
					Name:        "tag",
					Description: "Manage tags",
					SubCmds: []SubCommand{
						{
							Summary: "List tags and their targets", Name: "list",
							Alias:       "l",
							Description: "List tags and their targets\n\nBy default, a tracked remote tag will be included only if its target is different from the local tag. An untracked remote tag won't be listed. For a conflicted tag (both local and remote), old target revisions are preceded by a \"-\" and new target revisions are preceded by a \"+\".\n\nThe `-r` flag combined with revset expressions can be used for filtering. For example:\n\n* `jj tag list -r 'REV::'` shows tags whose targets are descendants of REV (similar to `git tag --contains REV`).\n\n* `jj tag list -r '::REV'` shows tags whose targets are ancestors of REV (similar to `git tag --merged REV`).",
							Args: []Arg{
								{Name: "NAMES", Description: "Show tags whose local name matches\n\nBy default, the specified pattern matches tag names with glob syntax. You can also use other [string pattern syntax].\n\n[string pattern syntax]: https://docs.jj-vcs.dev/latest/revsets/#string-patterns", Variadic: true},
							},
							Flags: []Flag{
								{Name: "all-remotes", Description: "Show all tracked and untracked remote tags including the ones whose targets are synchronized with the local tags", Value: "-a", ConflictingFlags: []string{"--remote", "-t", "-c"}},
								{Name: "remote", Description: "Show all tracked and untracked remote tags belonging to this remote\n\nCan be combined with `--tracked` or `--conflicted` to filter the tags shown (can be repeated.)\n\nBy default, the specified pattern matches remote names with glob syntax. You can also use other [string pattern syntax].\n\n[string pattern syntax]: https://docs.jj-vcs.dev/latest/revsets/#string-patterns", Value: "--remote", RequiresInput: true, ConflictingFlags: []string{"-a"}, InputType: "REMOTE"},
								{Name: "tracked", Description: "Show tracked remote tags only\n\nThis omits local Git-tracking tags by default.", Value: "-t", ConflictingFlags: []string{"-a"}},
								{Name: "conflicted", Description: "Show conflicted tags only", Value: "-c", ConflictingFlags: []string{"-a"}},
								{Name: "revision", Description: "Show tags whose local targets are in the given revisions\n\nNote that `-r deleted_tag` will not work since `deleted_tag` wouldn't have a local target.", Value: "-r", RequiresInput: true, InputType: "REVSETS"},
								{Name: "template", Description: "Render each tag using the given template\n\nAll 0-argument methods of the [`CommitRef` type][CommitRef] are available as keywords in the template expression. See [`jj help -k templates`][templates] for more information.\n\nThe default template can be set by the `templates.tag_list` setting.\n\n[CommitRef]: https://docs.jj-vcs.dev/latest/templates/#commitref-type\n\n[templates]: https://docs.jj-vcs.dev/latest/templates/", Value: "-T", RequiresInput: true, InputType: "TEMPLATE"},
								{Name: "sort", Description: "Sort tags based on the given key (or multiple keys)\n\nSuffix the key with `-` to sort in descending order of the value (e.g. `--sort name-`). Note that when using multiple keys, the first key is the most significant.\n\nThis defaults to the `ui.tag-list-sort-keys` setting.\n\nPossible values: `name`, `name-`, `author-name`, `author-name-`, `author-email`, `author-email-`, `author-date`, `author-date-`, `committer-name`, `committer-name-`, `committer-email`, `committer-email-`, `committer-date`, `committer-date-`", Value: "--sort", RequiresInput: true, InputType: "SORT_KEY"},
							},
						},
						{
							Summary: "Create or update tags", Name: "set",
							Alias:       "s",
							Description: "Create or update tags",
							Args: []Arg{
								{Name: "NAMES", Description: "Tag names to create or update", Variadic: true, Required: true},
							},
							Flags: []Flag{
								{Name: "revision", Description: "Target revision to point to\n\nDefault value: `@`", Value: "-r", Alias: "to", RequiresInput: true, InputType: "REVSET"},
								{Name: "allow-move", Description: "Allow moving existing tags", Value: "--allow-move"},
							},
						},
						{
							Summary: "Delete existing tags", Name: "delete",
							Alias:       "d",
							Description: "Delete existing tags\n\nRevisions referred to by the deleted tags are not abandoned.",
							Args: []Arg{
								{Name: "NAMES", Description: "Tag names to delete\n\nBy default, the specified pattern matches tag names with glob syntax. You can also use other [string pattern syntax].\n\n[string pattern syntax]: https://docs.jj-vcs.dev/latest/revsets/#string-patterns", Variadic: true, Required: true},
							},
							Flags: []Flag{},
						},
						{
							Summary: "Start tracking given remote tags", Name: "track",
							Description: "Start tracking given remote tags\n\nA tracked remote tag will be imported as a local tag of the same name. Changes to it will propagate to the existing local tag on future pulls.",
							Args: []Arg{
								{Name: "TAG[@REMOTE]", Description: "Tag name patterns or remote tag symbols to track\n\n`TAG` matches tag names using glob syntax by default. You can also use other [string pattern syntax].\n\n`TAG@REMOTE` resolves to a remote tag exactly.\n\n[string pattern syntax]: https://docs.jj-vcs.dev/latest/revsets/#string-patterns", Variadic: true, Required: true},
							},
							Flags: []Flag{
								{Name: "remote", Description: "Remote names to track\n\nBy default, the specified pattern matches remote names with glob syntax. You can also use other [string pattern syntax].\n\nIf no remote names are given, all remote tags matching the tag names will be tracked.\n\n[string pattern syntax]: https://docs.jj-vcs.dev/latest/revsets/#string-patterns", Value: "--remote", RequiresInput: true, InputType: "REMOTE"},
							},
						},
						{
							Summary: "Stop tracking given remote tags", Name: "untrack",
							Description: "Stop tracking given remote tags\n\nAn untracked remote tag is just a pointer to the last-fetched remote tag. It won't be imported as a local tag on future pulls.",
							Args: []Arg{
								{Name: "TAG[@REMOTE]", Description: "Tag name patterns or remote tag symbols to untrack\n\n`TAG` matches tag names using glob syntax by default. You can also use other [string pattern syntax].\n\n`TAG@REMOTE` resolves to a remote tag exactly.\n\n[string pattern syntax]: https://docs.jj-vcs.dev/latest/revsets/#string-patterns", Variadic: true, Required: true},
							},
							Flags: []Flag{
								{Name: "remote", Description: "Remote names to untrack\n\nBy default, the specified pattern matches remote names with glob syntax. You can also use other [string pattern syntax].\n\nIf no remote names are given, all remote tags matching the tag names will be untracked.\n\n[string pattern syntax]: https://docs.jj-vcs.dev/latest/revsets/#string-patterns", Value: "--remote", RequiresInput: true, InputType: "REMOTE"},
							},
						},
					},
				},
			},
		},
		{
			Name: "Journal",
			Commands: []Command{
				{
					Name:        "operation",
					Alias:       "op",
					Description: "Commands for working with the operation log\n\nSee the [operation log documentation] for more information.\n\n[operation log documentation]: https://docs.jj-vcs.dev/latest/operation-log/",
					SubCmds: []SubCommand{
						{
							Summary: "Show the operation log", Name: "log",
							Description: "Show the operation log\n\nLike other commands, `jj op log` snapshots the current working-copy changes and reconciles divergent operations. Use `--at-op=@ --ignore-working-copy` to inspect the current state without mutation.",
							Flags: []Flag{
								{Name: "template", Description: "Render each operation using the given template\n\nAll 0-argument methods of the [`Operation` type][Operation] are available as keywords in the template expression. See [`jj help -k templates`][templates] for more information.\n\nIf not specified, this defaults to the `templates.op_log` setting.\n\n[Operation]: https://docs.jj-vcs.dev/latest/templates/#operation-type\n\n[templates]: https://docs.jj-vcs.dev/latest/templates/", Value: "-T", RequiresInput: true, InputType: "TEMPLATE"},
								{Name: "limit", Description: "Limit number of operations to show\n\nApplied after operations are reordered topologically, but before being reversed.", Value: "-n", RequiresInput: true, InputType: "LIMIT"},
								{Name: "reversed", Description: "Show operations in the opposite order (older operations first)", Value: "--reversed"},
								{Name: "no-graph", Description: "Show a flat list of operations instead of a graph", Value: "-G"},
								{Name: "op-diff", Description: "Show changes to the repository at each operation", Value: "-d"},
								{Name: "patch", Description: "Show patch of modifications to changes (implies --op-diff)\n\nIf the previous version has different parents, it will be temporarily rebased to the parents of the new version, so the diff is not contaminated by unrelated changes.", Value: "-p"},
								{Name: "summary", Description: "For each path, show only whether it was modified, added, or deleted", Value: "-s", ConflictingFlags: []string{"--stat", "--types", "--name-only"}},
								{Name: "stat", Description: "Show a histogram of the changes", Value: "--stat", ConflictingFlags: []string{"-s", "--types", "--name-only"}},
								{Name: "types", Description: "For each path, show only its type before and after\n\nThe diff is shown as two letters. The first letter indicates the type before and the second letter indicates the type after. '-' indicates that the path was not present, 'F' represents a regular file, `L' represents a symlink, 'C' represents a conflict, and 'G' represents a Git submodule.", Value: "--types", ConflictingFlags: []string{"-s", "--stat", "--name-only"}},
								{Name: "name-only", Description: "For each path, show only its path\n\nTypically useful for shell commands like: `jj diff -r @- --name-only | xargs perl -pi -e's/OLD/NEW/g`", Value: "--name-only", ConflictingFlags: []string{"-s", "--stat", "--types"}},
								{Name: "git", Description: "Show a Git-format diff", Value: "--git", ConflictingFlags: []string{"--color-words"}},
								{Name: "color-words", Description: "Show a word-level diff with changes indicated only by color", Value: "--color-words", ConflictingFlags: []string{"--git"}},
								{Name: "ignore-all-space", Description: "Ignore whitespace when comparing lines", Value: "--ignore-all-space", ConflictingFlags: []string{"--ignore-space-change"}},
								{Name: "ignore-space-change", Description: "Ignore changes in amount of whitespace when comparing lines", Value: "--ignore-space-change", ConflictingFlags: []string{"--ignore-all-space"}},
								{Name: "tool", Description: "Generate diff by external command\n\nA builtin format can also be specified as `:<name>`. For example, `--tool=:git` is equivalent to `--git`.", Value: "--tool", RequiresInput: true, InputType: "TOOL"},
								{Name: "context", Description: "Number of lines of context to show", Value: "--context", RequiresInput: true, InputType: "CONTEXT"},
								{Name: "show-changes-in", Description: "Show only changed revisions matching the given revset expression\n\nIf no revisions are specified, this defaults to the `revsets.op-diff-changes-in` setting.", Value: "--show-changes-in", RequiresInput: true, InputType: "REVSETS"},
							},
						},
						{
							Summary: "Show changes to the repository in an operation", Name: "show",
							Description: "Show changes to the repository in an operation",
							Args: []Arg{
								{Name: "OPERATION", Description: "Show repository changes in this operation, compared to its parent(s)\n\nDefault value: `@`"},
							},
							Flags: []Flag{
								{Name: "no-graph", Description: "Show a flat list of modified changes instead of a graph", Value: "-G"},
								{Name: "template", Description: "Render the operation using the given template\n\nAll 0-argument methods of the [`Operation` type][Operation] are available as keywords in the template expression. See [`jj help -k templates`][templates] for more information.\n\nIf not specified, this defaults to the `templates.op_show` setting.\n\n[Operation]: https://docs.jj-vcs.dev/latest/templates/#operation-type\n\n[templates]: https://docs.jj-vcs.dev/latest/templates/", Value: "-T", RequiresInput: true, InputType: "TEMPLATE"},
								{Name: "patch", Description: "Show patch of modifications to changes\n\nIf the previous version has different parents, it will be temporarily rebased to the parents of the new version, so the diff is not contaminated by unrelated changes.", Value: "-p"},
								{Name: "no-op-diff", Description: "Do not show operation diff", Value: "--no-op-diff", ConflictingFlags: []string{"-p", "-s", "--stat", "--types", "--name-only", "--git", "--color-words", "--tool", "--context", "--ignore-all-space", "--ignore-space-change"}},
								{Name: "summary", Description: "For each path, show only whether it was modified, added, or deleted", Value: "-s", ConflictingFlags: []string{"--stat", "--types", "--name-only"}},
								{Name: "stat", Description: "Show a histogram of the changes", Value: "--stat", ConflictingFlags: []string{"-s", "--types", "--name-only"}},
								{Name: "types", Description: "For each path, show only its type before and after\n\nThe diff is shown as two letters. The first letter indicates the type before and the second letter indicates the type after. '-' indicates that the path was not present, 'F' represents a regular file, `L' represents a symlink, 'C' represents a conflict, and 'G' represents a Git submodule.", Value: "--types", ConflictingFlags: []string{"-s", "--stat", "--name-only"}},
								{Name: "name-only", Description: "For each path, show only its path\n\nTypically useful for shell commands like: `jj diff -r @- --name-only | xargs perl -pi -e's/OLD/NEW/g`", Value: "--name-only", ConflictingFlags: []string{"-s", "--stat", "--types"}},
								{Name: "git", Description: "Show a Git-format diff", Value: "--git", ConflictingFlags: []string{"--color-words"}},
								{Name: "color-words", Description: "Show a word-level diff with changes indicated only by color", Value: "--color-words", ConflictingFlags: []string{"--git"}},
								{Name: "tool", Description: "Generate diff by external command\n\nA builtin format can also be specified as `:<name>`. For example, `--tool=:git` is equivalent to `--git`.", Value: "--tool", RequiresInput: true, InputType: "TOOL"},
								{Name: "context", Description: "Number of lines of context to show", Value: "--context", RequiresInput: true, InputType: "CONTEXT"},
								{Name: "ignore-all-space", Description: "Ignore whitespace when comparing lines", Value: "--ignore-all-space", ConflictingFlags: []string{"--ignore-space-change"}},
								{Name: "ignore-space-change", Description: "Ignore changes in amount of whitespace when comparing lines", Value: "--ignore-space-change", ConflictingFlags: []string{"--ignore-all-space"}},
								{Name: "show-changes-in", Description: "Show only changed revisions matching the given revset expression\n\nIf no revisions are specified, this defaults to the `revsets.op-diff-changes-in` setting.", Value: "--show-changes-in", RequiresInput: true, InputType: "REVSETS"},
							},
						},
						{
							Summary: "Compare changes to the repository between two operations", Name: "diff",
							Description: "Compare changes to the repository between two operations",
							Flags: []Flag{
								{Name: "operation", Description: "Show repository changes in this operation, compared to its parent", Value: "--operation", Alias: "op", RequiresInput: true, ConflictingFlags: []string{"-f", "-t"}, InputType: "OPERATION"},
								{Name: "from", Description: "Show repository changes from this operation", Value: "-f", RequiresInput: true, ConflictingFlags: []string{"--operation"}, InputType: "FROM"},
								{Name: "to", Description: "Show repository changes to this operation", Value: "-t", RequiresInput: true, ConflictingFlags: []string{"--operation"}, InputType: "TO"},
								{Name: "no-graph", Description: "Show a flat list of modified changes instead of a graph", Value: "-G"},
								{Name: "patch", Description: "Show patch of modifications to changes\n\nIf the previous version has different parents, it will be temporarily rebased to the parents of the new version, so the diff is not contaminated by unrelated changes.", Value: "-p"},
								{Name: "summary", Description: "For each path, show only whether it was modified, added, or deleted", Value: "-s", ConflictingFlags: []string{"--name-only", "--stat", "--types"}},
								{Name: "stat", Description: "Show a histogram of the changes", Value: "--stat", ConflictingFlags: []string{"--name-only", "--summary", "--types"}},
								{Name: "types", Description: "For each path, show only its type before and after\n\nThe diff is shown as two letters. The first letter indicates the type before and the second letter indicates the type after. '-' indicates that the path was not present, 'F' represents a regular file, `L' represents a symlink, 'C' represents a conflict, and 'G' represents a Git submodule.", Value: "--types", ConflictingFlags: []string{"--summary", "--stat", "--name-only"}},
								{Name: "name-only", Description: "For each path, show only its path\n\nTypically useful for shell commands like: `jj diff -r @- --name-only | xargs perl -pi -e's/OLD/NEW/g`", Value: "--name-only", ConflictingFlags: []string{"--summary", "--stat", "--types"}},
								{Name: "git", Description: "Show a Git-format diff", Value: "--git", ConflictingFlags: []string{"--color-words"}},
								{Name: "color-words", Description: "Show a word-level diff with changes indicated only by color", Value: "--color-words", ConflictingFlags: []string{"--git"}},
								{Name: "tool", Description: "Generate diff by external command\n\nA builtin format can also be specified as `:<name>`. For example, `--tool=:git` is equivalent to `--git`.", Value: "--tool", RequiresInput: true, InputType: "TOOL"},
								{Name: "context", Description: "Number of lines of context to show", Value: "--context", RequiresInput: true, InputType: "CONTEXT"},
								{Name: "ignore-all-space", Description: "Ignore whitespace when comparing lines", Value: "--ignore-all-space", ConflictingFlags: []string{"--ignore-space-change"}},
								{Name: "ignore-space-change", Description: "Ignore changes in amount of whitespace when comparing lines", Value: "--ignore-space-change", ConflictingFlags: []string{"--ignore-all-space"}},
								{Name: "show-changes-in", Description: "Show only changed revisions matching the given revset expression\n\nIf no revisions are specified, this defaults to the `revsets.op-diff-changes-in` setting.", Value: "--show-changes-in", RequiresInput: true, InputType: "REVSETS"},
							},
						},
						{
							Summary: "Create a new operation that restores the repo to an earlier state", Name: "restore",
							Description: "Create a new operation that restores the repo to an earlier state\n\nThis restores the repo to the state at the specified operation, effectively undoing all later operations. It does so by creating a new operation.",
							Args: []Arg{
								{Name: "OPERATION", Description: "The operation to restore to\n\nUse `jj op log` to find an operation to restore to. Use e.g. `jj --at-op=<operation ID> log` before restoring to an operation to see the state of the repo at that operation.", Required: true},
							},
							Flags: []Flag{
								{Name: "what", Description: "What portions of the local state to restore (can be repeated)\n\nThis option is EXPERIMENTAL.\n\nDefault values: `repo`, `remote-tracking`\n\nPossible values: - `repo`: The jj repo state and local bookmarks - `remote-tracking`: The remote-tracking bookmarks. Do not restore these if you'd like to push after the undo", Value: "--what", RequiresInput: true, InputType: "WHAT"},
							},
						},
						{
							Summary: "Create a new operation that reverts an earlier operation", Name: "revert",
							Description: "Create a new operation that reverts an earlier operation\n\nThis reverts an individual operation by applying the inverse of the operation.",
							Args: []Arg{
								{Name: "OPERATION", Description: "The operation to revert\n\nUse `jj op log` to find an operation to revert.\n\nDefault value: `@`"},
							},
							Flags: []Flag{
								{Name: "what", Description: "What portions of the local state to restore (can be repeated)\n\nThis option is EXPERIMENTAL.\n\nDefault values: `repo`, `remote-tracking`\n\nPossible values: - `repo`: The jj repo state and local bookmarks - `remote-tracking`: The remote-tracking bookmarks. Do not restore these if you'd like to push after the undo", Value: "--what", RequiresInput: true, InputType: "WHAT"},
							},
						},
						{
							Summary: "Abandon operation history", Name: "abandon",
							Description: "Abandon operation history\n\nTo discard old operation history, use `jj op abandon ..<operation ID>`. It will abandon the specified operation and all its ancestors. The descendants will be reparented onto the root operation.\n\nTo discard recent operations, use `jj op restore <operation ID>` followed by `jj op abandon <operation ID>..@-`.\n\nPrevious versions of a change (or predecessors) are also discarded if they become unreachable from the operation history. The abandoned operations, commits, and other unreachable objects can later be garbage collected by using `jj util gc` command.",
							Args: []Arg{
								{Name: "OPERATION", Description: "The operation or operation range to abandon", Required: true},
							},
							Flags: []Flag{},
						},
						{
							Summary: "Make an operation part of the operation log", Name: "integrate",
							Description: "Make an operation part of the operation log\n\nBy default, operations are automatically integrated into the operation log, but `--no-integrate-operation` or internal errors may cause that to not happen. This command can then be used for making such operations part of the operation log.\n\nRunning this command on an operation that is already in the operation log (`jj op log`) has no effect.",
							Args: []Arg{
								{Name: "OPERATION", Description: "The operation to integrate", Required: true},
							},
							Flags: []Flag{},
						},
					},
				},
				{
					Name:        "undo",
					Description: "Undo the last operation\n\nIf used once after a normal (non-`undo`) operation, this will undo that last operation by restoring its parent. If `jj undo` is used repeatedly, it will restore increasingly older operations, going further back into the past.\n\nThere is also a complementary `jj redo` command that would instead move in the direction of the future after one or more `jj undo`s.\n\nUse `jj op log` to visualize the log of past operations, including a detailed description of any past undo/redo operations. See also `jj op restore` to explicitly restore an older operation by its id (available in the operation log).\n\nBy default, `jj undo` refuses to undo an operation that was performed in another workspace, since that is usually not what you meant to undo. Pass `--allow-cross-workspace` to undo it anyway, or use `jj op revert` to revert a specific operation.",
					Flags:       []Flag{{Name: "allow-cross-workspace", Description: "Allow undoing an operation that was performed in another workspace", Value: "--allow-cross-workspace"}},
				},
				{
					Name:        "redo",
					Description: "Redo the most recently undone operation\n\nThis is the natural counterpart of `jj undo`. Repeated invocations of `jj undo` and `jj redo` act similarly to Undo/Redo commands in a text editor.\n\nUse `jj op log` to visualize the log of past operations, including a detailed description of any past undo/redo operations. See also `jj op restore` to explicitly restore an older operation by its id (available in the operation log).\n\nBy default, `jj redo` refuses to redo an undo-operation that was performed in another workspace, since that is usually not what you meant to redo. Pass `--allow-cross-workspace` to redo it anyway, or use `jj op revert` to revert a specific undo operation.",
					Flags:       []Flag{{Name: "allow-cross-workspace", Description: "Allow redoing an undo-operation that was performed in another workspace", Value: "--allow-cross-workspace"}},
				},
			},
		},
		{
			Name: "Navigate",
			Commands: []Command{
				{
					Name:        "edit",
					Description: "Sets the specified revision as the working-copy revision\n\nNote: it is [generally recommended] to instead use `jj new` and `jj squash`.\n\n[generally recommended]: https://docs.jj-vcs.dev/latest/FAQ#how-do-i-resume-working-on-an-existing-change",
					Args: []Arg{
						{Name: "REVSET", Description: "The commit to edit [aliases: -r]", Required: true},
					},
					Flags: []Flag{},
				},
				{
					Name:        "next",
					Description: "Move the working-copy commit to the child revision\n\nThe command creates a new empty working copy revision that is the child of a descendant `offset` revisions ahead of the parent of the current working copy.\n\nFor example, when the offset is 1:\n\n  D        D @\n  |        |/\n  C @  =>  C\n  |/       |\n  B        B\n\nIf `--edit` is passed, the working copy revision is changed to the child of the current working copy revision.\n\n  D        D\n  |        |\n  C        C\n  |        |\n  B   =>   @\n  |        |\n  @        A",
					Args: []Arg{
						{Name: "OFFSET", Description: "How many revisions to move forward. Advances to the next child by default\n\nDefault value: `1`"},
					},
					Flags: []Flag{
						{Name: "edit", Description: "Instead of creating a new working-copy commit on top of the target commit (like `jj new`), edit the target commit directly (like `jj edit`)\n\nTakes precedence over config in `ui.movement.edit`; i.e. will negate `ui.movement.edit = false`", Value: "-e", ConflictingFlags: []string{"-n"}},
						{Name: "no-edit", Description: "The inverse of `--edit`\n\nTakes precedence over config in `ui.movement.edit`; i.e. will negate `ui.movement.edit = true`", Value: "-n", ConflictingFlags: []string{"-e"}},
						{Name: "conflict", Description: "Jump to the next conflicted descendant", Value: "--conflict"},
					},
				},
				{
					Name:        "prev",
					Description: "Change the working copy revision relative to the parent revision\n\nThe command creates a new empty working copy revision that is the child of an ancestor `offset` revisions behind the parent of the current working copy.\n\nFor example, when the offset is 1:\n\n  D @      D\n  |/       |\n  A   =>   A @\n  |        |/\n  B        B\n\nIf `--edit` is passed, the working copy revision is changed to the parent of the current working copy revision.\n\n  D @      D\n  |/       |\n  C   =>   @\n  |        |\n  B        B\n  |        |\n  A        A",
					Args: []Arg{
						{Name: "OFFSET", Description: "How many revisions to move backward. Moves to the parent by default\n\nDefault value: `1`"},
					},
					Flags: []Flag{
						{Name: "edit", Description: "Edit the parent directly, instead of moving the working-copy commit\n\nTakes precedence over config in `ui.movement.edit`; i.e. will negate `ui.movement.edit = false`", Value: "-e", ConflictingFlags: []string{"-n"}},
						{Name: "no-edit", Description: "The inverse of `--edit`\n\nTakes precedence over config in `ui.movement.edit`; i.e. will negate `ui.movement.edit = true`", Value: "-n", ConflictingFlags: []string{"-e"}},
						{Name: "conflict", Description: "Jump to the previous conflicted ancestor", Value: "--conflict"},
					},
				},
			},
		},
		{
			Name: "Tools",
			Commands: []Command{
				{
					Name:        "sign",
					Description: "Cryptographically sign a revision\n\nThis command requires configuring a [commit signing] backend.\n\n[commit signing]: https://docs.jj-vcs.dev/latest/config/#commit-signing",
					Flags: []Flag{
						{Name: "revision", Description: "What revision(s) to sign\n\nIf no revisions are specified, this defaults to the `revsets.sign` setting.\n\nNote that revisions are always re-signed.\n\nWhile that leads to discomfort for users, which sign with hardware devices, as of now we cannot reliably check if a commit is already signed by the user without creating a signature (see [#5786]).\n\n[#5786]: https://github.com/jj-vcs/jj/issues/5786", Value: "-r", RequiresInput: true, InputType: "REVSETS"},
						{Name: "key", Description: "The key used for signing", Value: "--key", RequiresInput: true, InputType: "KEY"},
					},
				},
				{
					Name:        "unsign",
					Description: "Drop a cryptographic signature\n\nSee also [commit signing] docs.\n\n[commit signing]: https://docs.jj-vcs.dev/latest/config/#commit-signing",
					Flags: []Flag{
						{Name: "revision", Description: "What revision(s) to unsign", Value: "-r", RequiresInput: true, InputType: "REVSETS"},
					},
				},
				{
					Name:        "run",
					Description: "Run a command across a set of revisions.\n\nChecks out each revision in an isolated working copy, runs the command, then amends the revision with the resulting working copy. By default, descendants are rebased on top of the amended revisions, propagating the diff. Use `--restore-descendants` to keep descendants' content unchanged instead, or `--ignore-changes` to run the command without rewriting any commits.\n\nThe command is executed with the following environment variables set:\n\n- JJ_CHANGE_ID - JJ_COMMIT_ID - JJ_WORKSPACE_ROOT\n\n### Example\n\n  # Run pre-commit on your local work\n  $ jj run -j 4 -- pre-commit run .github/pre-commit.yaml",
					Args: []Arg{
						{Name: "COMMAND", Description: "Command to run across all selected revisions", Required: true},
						{Name: "ARGS", Description: "Arguments to pass to the command\n\nHint: Use a `--` separator to allow passing arguments starting with `-`. For example `jj run --revisions=... -- cargo build --release`.", Variadic: true},
					},
					Flags: []Flag{
						{Name: "revision", Description: "The revisions to change", Value: "-r", RequiresInput: true, InputType: "REVSETS"},
						{Name: "jobs", Description: "How many processes should run in parallel\n\nOverrides the `run.jobs` config setting. Defaults to 1 if neither is set.", Value: "-j", RequiresInput: true, InputType: "JOBS"},
						{Name: "root", Description: "Run the command from the working-copy root in each commit instead of from the subdirectory `jj run` was invoked from", Value: "--root"},
						{Name: "exec", Description: "A no-op option to match the interface of `git rebase -x`", Value: "-x", ShortOnly: true},
						{Name: "clean", Description: "Delete each working copy before running the command\n\nBy default `jj run` reuses working copies between invocations so build artifacts are preserved. With `--clean`, every commit starts from a freshly checked-out tree.", Value: "--clean"},
						{Name: "restore-descendants", Description: "Preserve the content (not the diff) when rebasing descendants", Value: "--restore-descendants", ConflictingFlags: []string{"--ignore-changes"}},
						{Name: "passthrough", Description: "Pass through stdout and stderr directly to the terminal\n\nThe command's stdout and stderr are connected directly to the terminal (instead of being captured), so programs that behave differently on a TTY (e.g. colored output, progress bars) work as expected. Stdin is not inherited. Only one job is allowed since parallel jobs would interleave their output.", Value: "--passthrough"},
						{Name: "ignore-changes", Description: "Run the command without rewriting any commits.\n\nEach revision is checked out and the command is executed, but changes made to the working copy are discarded. Useful for read-only checks (tests, linters).\n\nThis option permits running on immutable commits without passing `--ignore-immutable`.", Value: "--ignore-changes", ConflictingFlags: []string{"--restore-descendants"}},
						{Name: "ignore-errors", Description: "Continue with remaining revisions when a command's exit code indicates failure\n\nAny changes made by a failed command will not be saved, but changes from successful commands are still applied atomically at the end.\n\nThe exit code from any failed command will not impact the exit code of `jj run` itself.", Value: "--ignore-errors"},
						{Name: "sparse-patterns", Description: "How to handle sparse patterns when running the command. This is controlled per `jj run` invocation.\n\nIf sparse patterns were inherited in a run and a subsequent run is passed `--sparse-args full`, but no `--clean`, then the command will run in fully materialized workspace together with all artifacts left from the previous run.\n\nDefault value: `copy`\n\nPossible values: - `copy`: Copy all sparse patterns from the current workspace - `full`: Include all files in the new workspace - `empty`: Clear all files from the workspace (it will be empty)", Value: "--sparse-patterns", RequiresInput: true, InputType: "SPARSE_PATTERNS"},
					},
				},
				{
					Name:        "sparse",
					Description: "Manage which paths from the working-copy commit are present in the working copy",
					SubCmds: []SubCommand{
						{
							Summary: "List the patterns that are currently present in the working copy", Name: "list",
							Description: "List the patterns that are currently present in the working copy\n\nBy default, a newly cloned or initialized repo will have have a pattern matching all files from the repo root. That pattern is rendered as `.` (a single period).",
							Flags:       []Flag{},
						},
						{
							Summary: "Update the patterns that are present in the working copy", Name: "set",
							Description: "Update the patterns that are present in the working copy\n\nFor example, if all you need is the `README.md` and the `lib/` directory, use `jj sparse set --clear --add README.md --add lib`. If you no longer need the `lib` directory, use `jj sparse set --remove lib`.",
							Flags: []Flag{
								{Name: "add", Description: "Patterns to add to the working copy", Value: "--add", RequiresInput: true, InputType: "ADD"},
								{Name: "remove", Description: "Patterns to remove from the working copy", Value: "--remove", RequiresInput: true, ConflictingFlags: []string{"--clear"}, InputType: "REMOVE"},
								{Name: "clear", Description: "Include no files in the working copy (combine with --add)", Value: "--clear", ConflictingFlags: []string{"--remove"}},
							},
						},
						{
							Summary: "Reset the patterns to include all files in the working copy", Name: "reset",
							Description: "Reset the patterns to include all files in the working copy",
							Flags:       []Flag{},
						},
						{
							Summary: "Start an editor to update the patterns that are present in the working copy", Name: "edit",
							Description: "Start an editor to update the patterns that are present in the working copy",
							Interactive: true,
							Flags:       []Flag{},
						},
					},
				},
				{
					Name:        "util",
					Description: "Infrequently used commands such as for generating shell completions",
					SubCmds: []SubCommand{
						{
							Summary: "Run backend-dependent garbage collection", Name: "gc",
							Description: "Run backend-dependent garbage collection.\n\nTo garbage-collect old operations and the commits/objects referenced by them, run `jj op abandon ..<some old operation>` before `jj util gc`.",
							Flags: []Flag{
								{Name: "expire", Description: "Time threshold\n\nBy default, only obsolete objects and operations older than 2 weeks are pruned.\n\nOnly the string \"now\" can be passed to this parameter. Support for arbitrary absolute and relative timestamps will come in a subsequent release.", Value: "--expire", RequiresInput: true, InputType: "EXPIRE"},
							},
						},
						{
							Summary: "Compare two files on disk", Name: "diff",
							Description: "Compare two files on disk",
							Args: []Arg{
								{Name: "PATH1", Description: "First path to compare", Required: true},
								{Name: "PATH2", Description: "Second path to compare", Required: true},
							},
							Flags: []Flag{
								{Name: "summary", Description: "For each path, show only whether it was modified, added, or deleted", Value: "-s", ConflictingFlags: []string{"--stat", "--types", "--name-only"}},
								{Name: "stat", Description: "Show a histogram of the changes", Value: "--stat", ConflictingFlags: []string{"-s", "--types", "--name-only"}},
								{Name: "types", Description: "For each path, show only its type before and after\n\nThe diff is shown as two letters. The first letter indicates the type before and the second letter indicates the type after. '-' indicates that the path was not present, 'F' represents a regular file, `L' represents a symlink, 'C' represents a conflict, and 'G' represents a Git submodule.", Value: "--types", ConflictingFlags: []string{"-s", "--stat", "--name-only"}},
								{Name: "name-only", Description: "For each path, show only its path\n\nTypically useful for shell commands like: `jj diff -r @- --name-only | xargs perl -pi -e's/OLD/NEW/g`", Value: "--name-only", ConflictingFlags: []string{"-s", "--stat", "--types"}},

								{Name: "git", Description: "Show a Git-format diff", Value: "--git"},
								{Name: "color-words", Description: "Show a word-level diff with changes indicated only by color", Value: "--color-words", ConflictingFlags: []string{"--git"}},
								{Name: "tool", Description: "Generate diff by external command\n\nA builtin format can also be specified as `:<name>`. For example, `--tool=:git` is equivalent to `--git`.", Value: "--tool", RequiresInput: true, InputType: "TOOL"},
								{Name: "context", Description: "Number of lines of context to show", Value: "--context", RequiresInput: true, InputType: "CONTEXT"},
								{Name: "ignore-all-space", Description: "Ignore whitespace when comparing lines", Value: "-w", ConflictingFlags: []string{"-b"}},
								{Name: "ignore-space-change", Description: "Ignore changes in amount of whitespace when comparing lines", Value: "-b", ConflictingFlags: []string{"-w"}},
							},
						},
						{
							Summary: "Print a command-line-completion script", Name: "completion",
							Description: "Print a command-line-completion script\n\nApply it by running one of these:\n\n- Bash: `source <(jj util completion bash)` - Fish: `jj util completion fish | source` - Nushell:\n\n  jj util completion nushell | save -f \"completions-jj.nu\"\n  use \"completions-jj.nu\" *  # Or `source \"completions-jj.nu\"`\n\n- Zsh:\n\n  autoload -U compinit\n  compinit\n  source <(jj util completion zsh)\n\nSee the docs on [command-line completion] for more details.\n\n[command-line completion]: https://docs.jj-vcs.dev/latest/install-and-setup/#command-line-completion",
							Args: []Arg{
								{Name: "SHELL", Description: "Possible values: `bash`, `elvish`, `fish`, `nushell`, `power-shell`, `zsh`", Required: true},
							},
							Flags: []Flag{},
						},
						{
							Summary: "Print the name of the backend used in the current repo", Name: "backend name",
							Description: "Print the name of the backend used in the current repo",
							Flags:       []Flag{},
						},
						{
							Summary: "Print the JSON schema for the jj TOML config format", Name: "config-schema",
							Description: "Print the JSON schema for the jj TOML config format",
							Flags:       []Flag{},
						},
						{
							Summary: "Execute an external command via jj", Name: "exec",
							Description: "Execute an external command via jj\n\nThis command will have access to the environment variable JJ_WORKSPACE_ROOT.\n\nThis is useful for arbitrary aliases.\n\n!! WARNING !!\n\nThe following technique just provides a convenient syntax for running arbitrary code on your system. Using it irresponsibly may cause damage ranging from breaking the behavior of `jj undo` to wiping your file system. Exercise the same amount of caution while writing these aliases as you would when typing commands into the terminal!\n\nThis feature may be removed or replaced by an embedded scripting language in the future.\n\nLet's assume you have a script called \"my-jj-script\" in your $PATH and you would like to execute it as \"jj my-script\". You would add the following line to your configuration file to achieve that:\n\n  [aliases]\n  my-script = [\"util\", \"exec\", \"--\", \"my-jj-script\"]\n  #                            ^^^^\n  # This makes sure that flags are passed to your script instead of parsed by jj.\n\nIf you don't want to manage your script as a separate file, you can even inline it into your config file:\n\n  [aliases]\n  my-inline-script = [\"util\", \"exec\", \"--\", \"bash\", \"-c\", \"\"\"\n  set -euo pipefail\n  echo \"Look Ma, everything in one file!\"\n  echo \"args: $@\"\n  \"\"\", \"\"]\n  #    ^^\n  # This last empty string will become \"$0\" in bash, so your actual arguments\n  # are all included in \"$@\" and start at \"$1\" as expected.\n\n> Note: Shebangs (e.g. `#!/usr/bin/env`) aren't necessary since you're > already explicitly passing your script into the right shell.",
							Args: []Arg{
								{Name: "COMMAND", Description: "External command to execute", Required: true},
								{Name: "ARGS", Description: "Arguments to pass to the external command", Variadic: true},
							},
							Flags: []Flag{},
						},
						{
							Summary: "Install Jujutsu's manpages to the provided path", Name: "install-man-pages",
							Description: "Install Jujutsu's manpages to the provided path",
							Args: []Arg{
								{Name: "PATH", Description: "The path where manpages will installed. An example path might be `/usr/share/man`. The provided path will be appended with `man1`, etc., as appropriate", Required: true},
							},
							Flags: []Flag{},
						},
						{
							Summary: "Print the CLI help for all subcommands in Markdown", Name: "markdown-help",
							Description: "Print the CLI help for all subcommands in Markdown",
							Flags:       []Flag{},
						},
						{
							Summary: "Snapshot the working copy if needed", Name: "snapshot",
							Description: "Snapshot the working copy if needed\n\nSnapshots the working copy and updates the working-copy commit if the working copy has changed since the last snapshot. Since almost every command snapshots the working copy, there is very little reason to run this command as a human; it is mostly meant for scripts.\n\nIf you want to see the ID of the current operation after this command, run `jj operation log --limit 1`. However, since that command also snapshots the working copy, there would be no need to run `jj util snapshot` first.\n\n### Example of programmatic snapshotting\n\nConsider the following:\n\n  $ echo content > new-file.txt\n  # At this point, `jj` does not know about `new-file.txt`.\n  $ ./my-script-that-runs-jj-commands\n  # Since the script ran `jj` commands, the changes to `new-file.txt` have\n  # been snapshotted in an operation, which you can see with:\n  $ jj operation log --patch\n\nIf `my-script-that-runs-jj-commands` has a \"sandwich\" of `jj util snapshot` at the beginning and end of the script, then the operation that captures `new-file.txt` will be distinct from the operations created by the `jj` commands in that script. In addition, the `jj operation log --patch` that you ran on the command-line after the script would also have its own operation if needed. However, without `jj util snapshot`, these operations will be mixed together in the operation log. If this is important to you, then `jj util snapshot` is useful here to explicitly trigger a snapshot.\n\n### Checking if the operation ID changed\n\nIf you want to compare \"before and after\" operation IDs, it may be better to use `jj operation log --no-graph --limit 1 -T id` to query for operation information, which you can store in a variable in a script. You can then compare these values as needed to figure out if anything changed during a `jj` command, such as:\n\n  start_op_id=\"$(jj op log -G -n 1 -T id)\"\n  jj git fetch || exit\n  fetch_op_id=\"$(jj op log -G -n 1 -T id)\"\n  if [[ \"${start_op_id}\" == \"${fetch_op_id}\" ]]; then\n    # Nothing was fetched.\n    exit 0\n  fi\n  jj rebase -r 'mutable()' -o 'trunk()'\n  rebase_op_id=\"$(jj op log -G -n 1 -T id)\"\n  if [[ \"${fetch_op_id}\" == \"${rebase_op_id}\" ]]; then\n    # Nothing was rebased.\n    exit 0\n  fi\n  echo \"Fetched and rebased!\"\n\nNote that `jj util snapshot` does not output an operation ID, so it is not suitable for checks such as these.",
							Flags:       []Flag{},
						},
					},
				},
				{
					Name:        "gerrit",
					Description: "Interact with Gerrit Code Review",
					SubCmds: []SubCommand{
						{
							Summary: "Upload changes to Gerrit for code review, or update existing changes", Name: "upload",
							Description: "Upload changes to Gerrit for code review, or update existing changes\n\nUploading a set of revisions to Gerrit creates a single \"change\" for each revision included in the revset and all their mutable ancestors. These changes will then be available for review on your Gerrit instance.\n\nIf a change already exists for a given revision (i.e. it contains the same `Change-Id`), this command will update the contents of the existing change to match.\n\nNote: Any commit in the given revset that does not have a `Change-Id` trailer will have one generated based on the Jujutsu change ID. This trailer is only added to the uploaded commit, which means the resulting commit ID uploaded to Gerrit may not match your local commit ID. As a result, you may encounter divergence when you fetch a merged change into your local repo. To address this, you can abandon your local change or rebase it on top of trunk with `jj rebase --skip-emptied ...`, which will resolve the divergence. Alternatively, you can add the following to your Jujutsu config to add `Change-Id` trailers to your local commits automatically before `jj gerrit upload` does:\n\n  [templates]\n  commit_trailers = '''\n  if(\n    !trailers.contains_key(\"Change-Id\"),\n    format_gerrit_change_id_trailer(self)\n  )\n  '''\n\nAlso see the [Jujutsu docs on Gerrit].\n\n[Jujutsu docs on Gerrit]: https://docs.jj-vcs.dev/latest/gerrit",
							Flags: []Flag{
								{Name: "revision", Description: "The revisions to upload to Gerrit\n\nAll mutable ancestors of specified revisions will also be pushed. This means that `jj gerrit upload -r foo` is equivalent to `jj gerrit upload -r 'mutable()::foo'`.\n\nIf this is not provided, `@` will be uploaded if it has a description, and `@-` will be uploaded otherwise.", Value: "-r", RequiresInput: true, InputType: "REVSETS"},
								{Name: "remote-branch", Description: "The location where your changes are intended to land\n\nThis should be a branch on the remote. The default is the `gerrit.default-remote-branch` setting.", Value: "-b", RequiresInput: true, InputType: "REMOTE_BRANCH"},
								{Name: "remote", Description: "The Gerrit remote to push to\n\nThis can point to any configured Git remote, or can be a full SSH URL. The default is the `gerrit.default-remote` setting.", Value: "--remote", RequiresInput: true, InputType: "REMOTE"},
								{Name: "dry-run", Description: "Only display what will change on the remote; do not push changes to Gerrit", Value: "-n"},
								{Name: "reviewer", Description: "Add these emails as a reviewer (can be repeated)", Value: "--reviewer", RequiresInput: true, InputType: "REVIEWER"},
								{Name: "cc", Description: "CC these emails on the change (can be repeated)", Value: "--cc", RequiresInput: true, InputType: "CC"},
								{Name: "label", Description: "Add the following labels configured by Gerrit (can be repeated)\n\nEach label can have a suffix of the value to set, such as \"+2\". The default is \"+1\" if no value is set.\n\nNote that Gerrit silently ignores labels not present on your Gerrit host.\n\nExamples: - `--label=Commit-Queue` will set the `Commit-Queue` label to +1. - `--label=Commit-Queue+2` will set it to +2.", Value: "-l", RequiresInput: true, InputType: "LABEL"},
								{Name: "topic", Description: "Apply a topic to the change\n\nChanges can be grouped by topic, and Gerrit can be configured to submit all changes in a topic together in a single click.\n\nSee https://gerrit-review.googlesource.com/Documentation/intro-user.html#topics.", Value: "--topic", RequiresInput: true, InputType: "TOPIC"},
								{Name: "hashtag", Description: "Apply a hashtag to the change (can be repeated)\n\nHashtags are freeform strings associated with a change, like on social media platforms. Similar to topics, hashtags can be used to group related changes together, and to search using the `hashtag:` operator. Unlike topics, a change can have multiple hashtags, and they are only used for informational grouping. Changes with the same hashtags are not necessarily submitted together.\n\nSee https://gerrit-review.googlesource.com/Documentation/intro-user.html#hashtags.", Value: "--hashtag", RequiresInput: true, InputType: "HASHTAG"},
								{Name: "message", Description: "The description for the patch set", Value: "-m", RequiresInput: true, InputType: "MESSAGE"},
								{Name: "edit", Description: "Push the change as a change edit\n\nTo push a change edit the underlying change needs to already exist on the Gerrit server. Change edits don't immediately create a new patch set, but need to be published from the web UI first. There can only be one edit for each change. Pushing a new change edit will replace the previous one.", Value: "--edit"},
								{Name: "wip", Description: "Mark the change as WIP (work in progress)\n\nSee https://gerrit-review.googlesource.com/Documentation/intro-user.html#wip.", Value: "--wip", ConflictingFlags: []string{"--ready"}},
								{Name: "ready", Description: "Mark the change as ready (no longer work in progress)", Value: "--ready", ConflictingFlags: []string{"--wip"}},
								{Name: "private", Description: "Mark the change as private\n\nSee https://gerrit-review.googlesource.com/Documentation/intro-user.html#private-changes.", Value: "--private", ConflictingFlags: []string{"--remove-private"}},
								{Name: "remove-private", Description: "Unmark the change as private", Value: "--remove-private", ConflictingFlags: []string{"--private"}},
								{Name: "publish-comments", Description: "Publish draft comments for the given change", Value: "--publish-comments", ConflictingFlags: []string{"--no-publish-comments"}},
								{Name: "no-publish-comments", Description: "Do not publish draft comments for the given change\n\nThis is only useful if the user has configured Gerrit to publish comments by default.", Value: "--no-publish-comments", ConflictingFlags: []string{"--publish-comments"}},
								{Name: "notify", Description: "Who to email notifications to (defaults to all)\n\nPossible values: - `none`: No emails - `owner`: Only the change owner is notified - `owner-reviewers`: Only the change owner and reviewers will be notified - `all`: All relevant users, including owner, reviewers, cc'd, users that have starred the change, and users who have configured a watch on files in the change", Value: "--notify", RequiresInput: true, InputType: "NOTIFY"},
								{Name: "submit", Description: "Directly submit the changes, bypassing code review", Value: "--submit"},
								{Name: "skip-validation", Description: "When --submit is provided, skip performing validations", Value: "--skip-validation"},
								{Name: "merged", Description: "Create a new change, even if the change has already been merged", Value: "--merged"},
								{Name: "ignore-attention-set", Description: "Do not modify the attention set upon uploading", Value: "--ignore-attention-set"},
								{Name: "deadline", Description: "The deadline after which the push should be aborted", Value: "--deadline", RequiresInput: true, InputType: "DEADLINE"},
								{Name: "custom", Description: "Send the following custom keyed values to Gerrit (can be repeated)\n\nSee https://gerrit-review.googlesource.com/Documentation/user-upload.html#custom_keyed_values", Value: "--custom", RequiresInput: true, InputType: "CUSTOM"},
								{Name: "option", Description: "Send a `git push -o` option (can be repeated)", Value: "-o", RequiresInput: true, InputType: "OPTION"},
								{Name: "trace", Description: "For debugging Gerrit\n\nSee https://gerrit-review.googlesource.com/Documentation/user-upload.html#trace", Value: "--trace", RequiresInput: true, InputType: "TRACE"},
							},
						},
					},
				},
				{
					Name:        "bench",
					Description: "Commands for benchmarking internal operations",
					SubCmds: []SubCommand{
						{
							Summary: "Find the common ancestor(s) of a set of commits", Name: "common-ancestors",
							Description: "Find the common ancestor(s) of a set of commits",
							Args: []Arg{
								{Name: "REVISION1", Description: "The first revision", Required: true},
								{Name: "REVISION2", Description: "The second revision", Required: true},
							},
							Flags: []Flag{
								{Name: "save-baseline", Description: "Name of baseline to save results", Value: "-s", RequiresInput: true, InputType: "SAVE_BASELINE"},
								{Name: "baseline", Description: "Name of baseline to compare with", Value: "-b", RequiresInput: true, InputType: "BASELINE"},
								{Name: "sample-size", Description: "Sample size for the benchmarks, which must be at least 10", Value: "--sample-size", RequiresInput: true, InputType: "SAMPLE_SIZE"},
							},
						},
						{
							Summary: "Checks if the first commit is an ancestor of the second commit", Name: "is-ancestor",
							Description: "Checks if the first commit is an ancestor of the second commit",
							Args: []Arg{
								{Name: "ANCESTOR", Description: "The first commit", Required: true},
								{Name: "DESCENDANT", Description: "The second commit", Required: true},
							},
							Flags: []Flag{
								{Name: "save-baseline", Description: "Name of baseline to save results", Value: "-s", RequiresInput: true, InputType: "SAVE_BASELINE"},
								{Name: "baseline", Description: "Name of baseline to compare with", Value: "-b", RequiresInput: true, InputType: "BASELINE"},
								{Name: "sample-size", Description: "Sample size for the benchmarks, which must be at least 10", Value: "--sample-size", RequiresInput: true, InputType: "SAMPLE_SIZE"},
							},
						},
						{
							Summary: "Resolve a commit ID prefix", Name: "resolve-prefix",
							Description: "Resolve a commit ID prefix",
							Args: []Arg{
								{Name: "PREFIX", Description: "The commit ID prefix to resolve", Required: true},
							},
							Flags: []Flag{
								{Name: "save-baseline", Description: "Name of baseline to save results", Value: "-s", RequiresInput: true, InputType: "SAVE_BASELINE"},
								{Name: "baseline", Description: "Name of baseline to compare with", Value: "-b", RequiresInput: true, InputType: "BASELINE"},
								{Name: "sample-size", Description: "Sample size for the benchmarks, which must be at least 10", Value: "--sample-size", RequiresInput: true, InputType: "SAMPLE_SIZE"},
							},
						},
						{
							Summary: "Walk the revisions in the revset", Name: "revset",
							Description: "Walk the revisions in the revset",
							Args: []Arg{
								{Name: "REVISIONS", Description: "Revisions to walk", Variadic: true},
							},
							Flags: []Flag{
								{Name: "file", Description: "Read revsets from file", Value: "-f", RequiresInput: true, InputType: "FILE"},
								{Name: "save-baseline", Description: "Name of baseline to save results", Value: "-s", RequiresInput: true, InputType: "SAVE_BASELINE"},
								{Name: "baseline", Description: "Name of baseline to compare with", Value: "-b", RequiresInput: true, InputType: "BASELINE"},
								{Name: "sample-size", Description: "Sample size for the benchmarks, which must be at least 10", Value: "--sample-size", RequiresInput: true, InputType: "SAMPLE_SIZE"},
							},
						},
					},
				},
				{
					Name:        "debug",
					Description: "Low-level commands not intended for users",
					SubCmds: []SubCommand{
						{
							Summary: "Show information about file copies detected", Name: "copy-detection",
							Description: "Show information about file copies detected",
							Args: []Arg{
								{Name: "REVISION", Description: "Show file copies detected in changed files in this revision, compared to its parent(s)"},
							},
							Flags: []Flag{},
						},
						{
							Summary: "Parse fileset expression", Name: "fileset",
							Description: "Parse fileset expression",
							Args: []Arg{
								{Name: "PATH", Description: "Fileset expression to parse", Required: true},
							},
							Flags: []Flag{},
						},
						{
							Summary: "Show commit index stats", Name: "index",
							Description: "Show commit index stats",
							Flags:       []Flag{},
						},
						{
							Summary: "Build changed-path index", Name: "index-changed-paths",
							Description: "Build changed-path index",
							Flags: []Flag{
								{Name: "limit", Description: "Limit number of revisions to index", Value: "-n", RequiresInput: true, InputType: "LIMIT"},
							},
						},
						{
							Summary: "Create a new repo in the given directory using the proof-of-concept simple backend", Name: "init-simple",
							Description: "Create a new repo in the given directory using the proof-of-concept simple backend",
							Args: []Arg{
								{Name: "DESTINATION", Description: "The destination directory"},
							},
							Flags: []Flag{},
						},
						{
							Summary: "Show information about the local working copy state", Name: "local-working-copy",
							Description: "Show information about the local working copy state",
							Flags:       []Flag{},
						},
						{
							Summary: "Rebuild commit index", Name: "reindex",
							Description: "Rebuild commit index",
							Flags:       []Flag{},
						},
						{
							Summary: "Evaluate revset to full commit IDs", Name: "revset",
							Description: "Evaluate revset to full commit IDs",
							Args: []Arg{
								{Name: "REVISION", Description: "The revset to evaluate", Required: true},
							},
							Flags: []Flag{
								{Name: "no-resolve", Description: "Do not resolve and evaluate expression", Value: "--no-resolve"},
								{Name: "no-optimize", Description: "Do not rewrite expression to optimized form", Value: "--no-optimize"},
							},
						},
						{
							Summary: "[DEPRECATED] Trigger a snapshot in the op log", Name: "snapshot",
							Description: "[DEPRECATED] Trigger a snapshot in the op log",
							Flags:       []Flag{},
						},
						{
							Summary: "Show stats of stacked table", Name: "stacked-table",
							Description: "Show stats of stacked table",
							Args: []Arg{
								{Name: "DIR", Description: "Path to table store directory", Required: true},
							},
							Flags: []Flag{
								{Name: "key-size", Description: "Key size in bytes", Value: "-n", RequiresInput: true, InputType: "KEY_SIZE"},
							},
						},
						{
							Summary: "Parse a template", Name: "template",
							Description: "Parse a template",
							Args: []Arg{
								{Name: "TEMPLATE", Description: "The template to parse", Required: true},
							},
							Flags: []Flag{},
						},
						{
							Summary: "List the recursive entries of a tree", Name: "tree",
							Description: "List the recursive entries of a tree",
							Args: []Arg{
								{Name: "PATHS", Description: "Paths to list", Variadic: true},
							},
							Flags: []Flag{
								{Name: "revision", Description: "The revision", Value: "-r", RequiresInput: true, ConflictingFlags: []string{"--id"}, InputType: "REVSET"},
								{Name: "id", Description: "The tree ID", Value: "--id", RequiresInput: true, ConflictingFlags: []string{"-r"}, InputType: "ID"},
								{Name: "dir", Description: "The directory", Value: "--dir", RequiresInput: true, InputType: "DIR"},
							},
						},
						{
							Summary: "Show information about the working copy state", Name: "working-copy",
							Description: "Show information about the working copy state",
							Flags:       []Flag{},
						},
					},
				},
				{
					Name:        "debug object",
					Description: "Show information about an operation and its view",
					SubCmds: []SubCommand{
						{
							Summary: "Show information about a commit", Name: "commit",
							Description: "Show information about a commit",
							Args: []Arg{
								{Name: "ID", Description: "The commit ID to show", Required: true},
							},
							Flags: []Flag{},
						},
						{
							Summary: "Show information about a file", Name: "file",
							Description: "Show information about a file",
							Args: []Arg{
								{Name: "PATH", Description: "The path of the file", Required: true},
								{Name: "ID", Description: "The file ID to show"},
							},
							Flags: []Flag{
								{Name: "revision", Description: "The revision", Value: "-r", RequiresInput: true, InputType: "REVISION"},
							},
						},
						{
							Summary: "Show information about an operation", Name: "operation",
							Description: "Show information about an operation",
							Args: []Arg{
								{Name: "ID", Description: "The operation ID to show", Required: true},
							},
							Flags: []Flag{},
						},
						{
							Summary: "Show information about a symlink", Name: "symlink",
							Description: "Show information about a symlink",
							Args: []Arg{
								{Name: "PATH", Description: "The path of the symlink", Required: true},
								{Name: "ID", Description: "The symlink ID to show"},
							},
							Flags: []Flag{
								{Name: "revision", Description: "The revision", Value: "-r", RequiresInput: true, InputType: "REVISION"},
							},
						},
						{
							Summary: "Show information about a tree", Name: "tree",
							Description: "Show information about a tree",
							Args: []Arg{
								{Name: "DIR", Description: "The directory of the tree", Required: true},
								{Name: "ID", Description: "The tree ID to show"},
							},
							Flags: []Flag{
								{Name: "revision", Description: "The revision", Value: "-r", RequiresInput: true, InputType: "REVISION"},
							},
						},
						{
							Summary: "Show information about a view", Name: "view",
							Description: "Show information about a view",
							Args: []Arg{
								{Name: "ID", Description: "The view ID to show"},
							},
							Flags: []Flag{
								{Name: "op", Description: "The operation", Value: "--op", RequiresInput: true, InputType: "OP"},
							},
						},
					},
				},
				{
					Name:        "debug watchman",
					Description: "Commands for interacting with watchman",
					SubCmds: []SubCommand{
						{
							Summary: "Check whether `watchman` is enabled and whether it's correctly installed", Name: "status",
							Description: "Check whether `watchman` is enabled and whether it's correctly installed",
							Flags:       []Flag{},
						},
						{
							Summary: "Query the watchman clock", Name: "query-clock",
							Description: "Query the watchman clock",
							Flags:       []Flag{},
						},
						{
							Summary: "Query changed files from watchman", Name: "query-changed-files",
							Description: "Query changed files from watchman",
							Flags:       []Flag{},
						},
						{
							Summary: "Reset the watchman clock", Name: "reset-clock",
							Description: "Reset the watchman clock",
							Flags:       []Flag{},
						},
					},
				},
				{
					Name:        "version",
					Description: "Display version information",
					Flags:       []Flag{},
				},
				{
					Name:        "help",
					Description: "Print this message or the help of the given subcommand(s)",
					Args: []Arg{
						{Name: "COMMAND", Description: "Print help for the subcommand(s)", Variadic: true},
					},
					SubCmds: []SubCommand{
						{Summary: "Named pointers to revisions (similar to Git's branches)", Name: "bookmarks", Value: "-k bookmarks", Description: "Named pointers to revisions (similar to Git's branches)"},
						{Summary: "How and where to set configuration options", Name: "config", Value: "-k config", Description: "How and where to set configuration options"},
						{Summary: "A functional language for selecting a set of files", Name: "filesets", Value: "-k filesets", Description: "A functional language for selecting a set of files"},
						{Summary: "Definitions of various terms", Name: "glossary", Value: "-k glossary", Description: "Definitions of various terms"},
						{Summary: "A functional language for selecting a set of revision", Name: "revsets", Value: "-k revsets", Description: "A functional language for selecting a set of revision"},
						{Summary: "A functional language to customize command output", Name: "templates", Value: "-k templates", Description: "A functional language to customize command output"},
						{Summary: "Show a tutorial to get started with jj", Name: "tutorial", Value: "-k tutorial", Description: "Show a tutorial to get started with jj"},
					},
					Flags: []Flag{},
				},
			},
		},
		{
			Name: "Setup",
			Commands: []Command{
				{
					Name:        "git",
					Description: "Commands for working with Git remotes and the underlying Git repo\n\nSee this [comparison], including a [table of commands].\n\n[comparison]: https://docs.jj-vcs.dev/latest/git-comparison/.\n\n[table of commands]: https://docs.jj-vcs.dev/latest/git-command-table",
					SubCmds: []SubCommand{
						{
							Summary: "Create a new repo backed by a clone of a Git repo", Name: "clone",
							Description: "Create a new repo backed by a clone of a Git repo",
							Args: []Arg{
								{Name: "SOURCE", Description: "URL or path of the Git repo to clone\n\nLocal path will be resolved to absolute form.", Required: true},
								{Name: "DESTINATION", Description: "Specifies the target directory for the Jujutsu repository clone. If not provided, defaults to a directory named after the last component of the source URL. The full directory path will be created if it doesn't exist"},
							},
							Flags: []Flag{
								{Name: "remote", Description: "Name of the newly created remote\n\nDefault value: `origin`", Value: "--remote", RequiresInput: true, InputType: "REMOTE_NAME"},
								{Name: "depth", Description: "Create a shallow clone of the given depth", Value: "--depth", RequiresInput: true, InputType: "DEPTH"},
								{Name: "branch", Description: "Name of the branch to fetch and use as the parent of the working-copy change (can be repeated)\n\nIf not present, all branches are fetched and the repository's default branch is used as parent of the working-copy change.\n\nBy default, the specified pattern matches branch names with glob syntax, but only `*` is expanded. Other wildcard characters such as `?` are *not* supported. Patterns can be repeated or combined with [logical operators] to specify multiple branches, but only union and negative intersection are supported. If there are multiple matching branches, the first exact branch name is used as the working-copy parent.\n\nExamples: `push-*`, `(push-* | foo/*) ~ foo/unwanted`\n\n[logical operators]: https://docs.jj-vcs.dev/latest/revsets/#string-patterns", Value: "-b", RequiresInput: true, InputType: "BRANCH"},
								{Name: "colocate", Description: "Colocate the Jujutsu repo with the git repo\n\nSpecifies that the `jj` repo should also be a valid `git` repo, allowing the use of both `jj` and `git` commands in the same directory.\n\nThe repository will contain a `.git` dir in the top-level. Regular Git tools will be able to operate on the repo.\n\n**This is the default**, and this option has no effect, unless the [git.colocate config] is set to `false`.\n\n[git.colocate config]: https://docs.jj-vcs.dev/latest/config/#default-colocation", Value: "--colocate", ConflictingFlags: []string{"--no-colocate"}},
								{Name: "no-colocate", Description: "Disable colocation of the Jujutsu repo with the git repo\n\nPrevent Git tools that are unaware of `jj` and regular Git commands from operating on the repo. The Git repository that stores most of the repo data will be hidden inside a sub-directory of the `.jj` directory.\n\nSee [colocation docs] for some minor advantages of non-colocated workspaces.\n\n[colocation docs]: https://docs.jj-vcs.dev/latest/git-compatibility/#colocated-jujutsugit-workspaces", Value: "--no-colocate", ConflictingFlags: []string{"--colocate"}},
								{Name: "object-hash", Description: "Object hash algorithm for the local Git repository.\n\n*Must* match the remote's hash algorithm, otherwise the operation will fail. Most existing repositories today still use the classic SHA-1 format, which is also the default if not configured otherwise by the [git.object-hash config].\n\nSee also Git's [hash-function-transition] document for an in-depth explanation of the migration towards stronger hash functions.\n\n[git.object-hash config]: https://docs.jj-vcs.dev/latest/config/#default-object-hash-format [hash-function-transition]: https://git-scm.com/docs/hash-function-transition\n\nPossible values: `sha1`, `sha256`", Value: "--object-hash", RequiresInput: true, InputType: "OBJECT_HASH"},
								{Name: "tag", Description: "Fetch only some of the tags (can be repeated)\n\nBy default, the specified pattern matches tag names with glob syntax, but only `*` is expanded. Other wildcard characters such as `?` are *not* supported. Patterns can be repeated or combined with [logical operators] to specify multiple tags, but only union and negative intersection are supported.\n\n[logical operators]: https://docs.jj-vcs.dev/latest/revsets/#string-patterns", Value: "-t", RequiresInput: true, InputType: "TAG"},
							},
						},
						{
							Summary: "Create a new Git backed repo", Name: "init",
							Description: "Create a new Git backed repo.\n\nTo use an existing Git repository as the backing store, run `jj git init` from that repository's root directory. This is the usual way to start using Jujutsu in an existing Git checkout. See [colocation docs].\n\nIf the setting `git.colocate` has the value `false`, then new repositories will not be colocated. Pass `--colocate` to override this.\n\n[colocation docs]: https://docs.jj-vcs.dev/latest/git-compatibility/#creating-a-repo-backed-by-an-existing-git-repo",
							Args: []Arg{
								{Name: "DESTINATION", Description: "The destination directory where the `jj` repo will be created. If the directory does not exist, it will be created. If no directory is given, the current directory is used\n\nDefault value: `.`"},
							},
							Flags: []Flag{
								{Name: "object-hash", Description: "Object hash algorithm for the newly created Git repository.\n\nCorresponds to `git init`'s `--object-format` option. If not given, the [git.object-hash config] determines the default value.\n\nNote that the object hash cannot currently be changed for an existing repo, and not all code forges support SHA-256 repositories yet. See also Git's [hash-function-transition] document for an in-depth explanation of the migration towards stronger hash functions.\n\n[git.object-hash config]: https://docs.jj-vcs.dev/latest/config/#default-object-hash-format [hash-function-transition]: https://git-scm.com/docs/hash-function-transition\n\nPossible values: `sha1`, `sha256`", Value: "--object-hash", RequiresInput: true, ConflictingFlags: []string{"--git-repo"}, InputType: "OBJECT_HASH"},
								{Name: "colocate", Description: "Colocate the workspace of the Jujutsu repo with the Git repo\n\nSpecifies that the workspace of the `jj` repo should also be a valid `git` repo, allowing the use of both `jj` and `git` commands in the same directory. The workspace will contain a `.git` dir in the top-level, so regular Git tools will be able to operate on the repo.\n\n**This is the default** (and this option has no effect) unless the [`git.colocate` config] is set to `false`.\n\nThe `--colocate` option is equivalent to `--git-repo=DESTINATION`. These options are mutually exclusive.\n\n[`git.colocate` config]: https://docs.jj-vcs.dev/latest/config/#default-colocation", Value: "--colocate", ConflictingFlags: []string{"--no-colocate", "--git-repo"}},
								{Name: "no-colocate", Description: "Disable colocation for the workspace of the Jujutsu repo with the Git repo\n\nPrevent Git tools that are unaware of `jj` and regular Git commands from operating on the repo. The Git repository that stores most of the repo data will be hidden inside a sub-directory of the `.jj` directory.\n\nSee [colocation docs] for some minor advantages of non-colocated workspaces.\n\n[colocation docs]: https://docs.jj-vcs.dev/latest/git-compatibility/#colocated-jujutsugit-workspaces", Value: "--no-colocate", ConflictingFlags: []string{"--colocate", "--git-repo"}},
								{Name: "git-repo", Description: "Specifies a path to an **existing** git repository to be used as the backing git repo for the newly created `jj` repo.\n\nIf the specified `--git-repo` path is the same as `DESTINATION`, then a [colocated workspace] will be created, and both `jj` and `git` commands will work on the repo. The `git.colocate` setting is ignored in this case.\n\nIf the specified `--git-repo` path is outside of the given `DESTINATION`, then the Jujutsu workspace will store a reference to the external Git repository (not a colocated workspace). This option is mutually exclusive with `--colocate`.\n\n[colocated workspace]: https://docs.jj-vcs.dev/latest/git-compatibility/#colocated-jujutsugit-workspaces", Value: "--git-repo", RequiresInput: true, ConflictingFlags: []string{"--colocate", "--no-colocate", "--object-hash"}, InputType: "GIT_REPO"},
							},
						},
						{
							Summary: "Show the underlying Git directory of a repository using the Git backend", Name: "root",
							Description: "Show the underlying Git directory of a repository using the Git backend",
							Flags:       []Flag{},
						},
					},
				},
				{
					Name:        "git colocation",
					Description: "Manage Jujutsu repository colocation with Git",
					SubCmds: []SubCommand{
						{
							Summary: "Convert into a colocated Jujutsu/Git repository", Name: "enable",
							Description: "Convert into a colocated Jujutsu/Git repository\n\nThis moves the underlying Git repository that is found inside the .jj directory to the root of the Jujutsu workspace. This allows you to use Git commands directly in the Jujutsu workspace.",
							Flags:       []Flag{},
						},
						{
							Summary: "Convert into a non-colocated Jujutsu/Git repository", Name: "disable",
							Description: "Convert into a non-colocated Jujutsu/Git repository\n\nThis moves the Git repository that is at the root of the Jujutsu workspace into the .jj directory. Once this is done you will no longer be able to use Git commands directly in the Jujutsu workspace.",
							Flags:       []Flag{},
						},
						{
							Summary: "Show the current colocation status", Name: "status",
							Description: "Show the current colocation status",
							Flags:       []Flag{},
						},
					},
				},
				{
					Name:        "workspace",
					Description: "Commands for working with workspaces\n\nWorkspaces let you add additional working copies attached to the same repo. A common use case is so you can run a slow build or test in one workspace while you're continuing to write code in another workspace.\n\nEach workspace has its own working-copy commit. When you have more than one workspace attached to a repo, they are indicated by `<workspace name>@` in `jj log`.\n\nEach workspace also has own sparse patterns.",
					SubCmds: []SubCommand{
						{
							Summary: "List workspaces", Name: "list",
							Description: "List workspaces",
							Flags: []Flag{
								{Name: "template", Description: "Render each workspace using the given template\n\nAll 0-argument methods of the [`WorkspaceRef` type][WorkspaceRef] are available as keywords in the template expression. See [`jj help -k templates`][templates] for more information.\n\nThe default template can be set by the `templates.workspace_list` setting.\n\n[WorkspaceRef]: https://docs.jj-vcs.dev/latest/templates/#workspaceref-type\n\n[templates]: https://docs.jj-vcs.dev/latest/templates/", Value: "-T", RequiresInput: true, InputType: "TEMPLATE"},
							},
						},
						{
							Summary: "Show the workspace root directory", Name: "root",
							Description: "Show the workspace root directory",
							Flags: []Flag{
								{Name: "name", Description: "Name of the workspace (defaults to current)", Value: "--name", RequiresInput: true, InputType: "NAME"},
							},
						},
						{
							Summary: "Add a workspace", Name: "add",
							Description: "Add a workspace\n\nBy default, the new workspace inherits the sparse patterns of the current workspace. You can override this with the `--sparse-patterns` option.",
							Args: []Arg{
								{Name: "DESTINATION", Description: "Where to create the new workspace", Required: true},
							},
							Flags: []Flag{
								{Name: "name", Description: "A name for the workspace\n\nTo override the default, which is the basename of the destination directory.", Value: "--name", RequiresInput: true, InputType: "NAME"},
								{Name: "revision", Description: "A list of parent revisions for the working-copy commit of the newly created workspace. You may specify nothing, or any number of parents.\n\nIf no revisions are specified, the new workspace will be created, and its working-copy commit will exist on top of the parent(s) of the working-copy commit in the current workspace, i.e. they will share the same parent(s).\n\nIf any revisions are specified, the new workspace will be created, and the new working-copy commit will be created with all these revisions as parents, i.e. the working-copy commit will exist as if you had run `jj new r1 r2 r3 ...`.", Value: "-r", RequiresInput: true, InputType: "REVSETS"},
								{Name: "message", Description: "The change description to use", Value: "-m", RequiresInput: true, NeedsQuotes: true, InputType: "MESSAGE"},
								{Name: "colocate", Description: "Create a corresponding Git worktree for this workspace\n\nBy default, a Git worktree is created when the current workspace is colocated and the [git.colocate config] is `true`.\n\n[git.colocate config]: https://docs.jj-vcs.dev/latest/config/#default-colocation", Value: "--colocate", ConflictingFlags: []string{"--no-colocate"}},
								{Name: "no-colocate", Description: "Do not create a Git worktree for this workspace", Value: "--no-colocate", ConflictingFlags: []string{"--colocate"}},
								{Name: "sparse-patterns", Description: "How to handle sparse patterns when creating a new workspace\n\nDefault value: `copy`\n\nPossible values: - `copy`: Copy all sparse patterns from the current workspace - `full`: Include all files in the new workspace - `empty`: Clear all files from the workspace (it will be empty)", Value: "--sparse-patterns", RequiresInput: true, InputType: "SPARSE_PATTERNS"},
							},
						},
						{
							Summary: "Renames the current workspace", Name: "rename",
							Description: "Renames the current workspace",
							Args: []Arg{
								{Name: "NEW_WORKSPACE_NAME", Description: "The name of the workspace to update to", Required: true},
							},
							Flags: []Flag{},
						},
						{
							Summary: "Stop tracking a workspace's working-copy commit in the repo", Name: "forget",
							Description: "Stop tracking a workspace's working-copy commit in the repo\n\nThe workspace will not be touched on disk. It can be deleted from disk before or after running this command.",
							Args: []Arg{
								{Name: "WORKSPACES", Description: "Names of the workspaces to forget. By default, forgets only the current workspace", Variadic: true},
							},
							Flags: []Flag{},
						},
						{
							Summary: "Remove a workspace and its working-copy files from disk", Name: "remove",
							Description: "Remove a workspace and its working-copy files from disk\n\nThe workspace directory and its contents are removed from disk. The working-copy state is snapshotted into a commit before the workspace is removed. The main workspace cannot be removed.",
							Args:        []Arg{{Name: "WORKSPACES", Description: "Names of the workspaces to remove", Variadic: true, Required: true}},
							Flags:       []Flag{},
						},
						{
							Summary: "Update a workspace that has become stale", Name: "update-stale",
							Description: "Update a workspace that has become stale\n\nSee the [stale working copy documentation] for more information.\n\n[stale working copy documentation]: https://docs.jj-vcs.dev/latest/working-copy/#stale-working-copy",
							Flags:       []Flag{},
						},
					},
				},
				{
					Name:        "config",
					Description: "Manage config options\n\nOperates on jj configuration, which comes from the config file and environment variables.\n\nSee [`jj help -k config`][config] to know more about file locations, supported config options, and other details about `jj config`.\n\n[config]: https://docs.jj-vcs.dev/latest/config/",
					SubCmds: []SubCommand{
						{
							Summary: "Get the value of a given config option.", Name: "get",
							Alias:       "g",
							Description: "Get the value of a given config option.\n\nUnlike `jj config list`, the result of `jj config get` is printed without extra formatting and therefore is usable in scripting. For example:\n\n$ jj config list user.name user.name=\"Martin von Zweigbergk\" $ jj config get user.name Martin von Zweigbergk",
							Args: []Arg{
								{Name: "NAME", Description: "", Required: true},
							},
							Flags: []Flag{},
						},
						{
							Summary: "List variables set in config files, along with their values", Name: "list",
							Alias:       "l",
							Description: "List variables set in config files, along with their values",
							Args: []Arg{
								{Name: "NAME", Description: "An optional name of a specific config option to look up"},
							},
							Flags: []Flag{
								{Name: "template", Description: "Render each variable using the given template\n\nThe following keywords are available in the template expression:\n\n* `name: String`: Config name, in [TOML's \"dotted key\" format]. * `value: ConfigValue`: Value to be formatted in TOML syntax. * `overridden: Boolean`: True if the value is shadowed by other. * `source: String`: Source of the value. * `path: Option<FsPath>`: Path to the config file.\n\nCan be overridden by the `templates.config_list` setting. To see a detailed config list, use the `builtin_config_list_detailed` template.\n\nSee [`jj help -k templates`][templates] for more information.\n\n[TOML's \"dotted key\" format]: https://toml.io/en/v1.0.0#keys\n\n[templates]: https://docs.jj-vcs.dev/latest/templates/", Value: "-T", RequiresInput: true, InputType: "TEMPLATE"},
								{Name: "include-defaults", Description: "Whether to explicitly include built-in default values in the list", Value: "--include-defaults", ConflictingFlags: []string{"--user", "--repo", "--workspace"}},
								{Name: "include-overridden", Description: "Allow printing overridden values", Value: "--include-overridden"},
								{Name: "user", Description: "Target the user-level config", Value: "--user", ConflictingFlags: []string{"--repo", "--workspace"}},
								{Name: "repo", Description: "Target the repo-level config", Value: "--repo", ConflictingFlags: []string{"--user", "--workspace"}},
								{Name: "workspace", Description: "Target the workspace-level config", Value: "--workspace", ConflictingFlags: []string{"--user", "--repo"}},
							},
						},
						{
							Summary: "Print the paths to the config files", Name: "path",
							Alias:       "p",
							Description: "Print the paths to the config files\n\nA config file at that path may or may not exist.\n\nIf `--repo` or `--workspace` is specified and the config file does not exist, jj will generate a new config directory for this repo/workspace and print the path to the config file in that directory.\n\nSee `jj config edit` if you'd like to immediately edit a file.",
							Flags: []Flag{
								{Name: "user", Description: "Target the user-level config", Value: "--user", ConflictingFlags: []string{"--repo", "--workspace"}},
								{Name: "repo", Description: "Target the repo-level config", Value: "--repo", ConflictingFlags: []string{"--user", "--workspace"}},
								{Name: "workspace", Description: "Target the workspace-level config", Value: "--workspace", ConflictingFlags: []string{"--user", "--repo"}},
							},
							RequiredFlagGroup: []string{"--user", "--repo", "--workspace"},
							RequiredUsage:     "<--user|--repo|--workspace>",
						},
						{
							Summary: "Update a config file to set the given option to a given value", Name: "set",
							Alias:           "s",
							Description:     "Update a config file to set the given option to a given value",
							FlagsBeforeArgs: true,
							Args: []Arg{
								{Name: "NAME", Description: "", Required: true},
								{Name: "VALUE", Description: "New value to set\n\nThe value should be specified as a TOML expression. If string value isn't enclosed by any TOML constructs (such as apostrophes or array notation), quotes can be omitted. Note that the value may also need shell quoting. TOML multi-line strings can be useful if the value contains apostrophes. For example, to set `foo.bar` to the string \"{don't}\" use `jj config set --user foo.bar \"'''{don't}'''\"`. This is valid in both Bash and Fish.\n\nAlternative, e.g. to avoid dealing with shell quoting, use `jj config edit` to edit the TOML file directly.", Required: true},
							},
							Flags: []Flag{
								{Name: "user", Description: "Target the user-level config", Value: "--user", ConflictingFlags: []string{"--repo", "--workspace", "--file"}},
								{Name: "repo", Description: "Target the repo-level config", Value: "--repo", ConflictingFlags: []string{"--user", "--workspace", "--file"}},
								{Name: "workspace", Description: "Target the workspace-level config", Value: "--workspace", ConflictingFlags: []string{"--user", "--repo", "--file"}},
								{Name: "file", Description: "Target the config file specified by the given path\n\nThe path must point to a valid configuration file location recognized by Jujutsu (such as a user/repo/workspace config, a file inside a `conf.d/` directory, or any file loaded via system configs, `$JJ_CONFIG`, or `--config-file`).\n\nUnlike the global `--config-file` option (which loads an extra config file when running commands), this option specifies which file to inspect, edit, or modify on disk.\n\nIf the file does not exist, commands like `set` and `edit` will create it and any missing parent directories.", Value: "--file", RequiresInput: true, InputType: "PATH", ConflictingFlags: []string{"--user", "--repo", "--workspace"}},
							},
							RequiredFlagGroup: []string{"--user", "--repo", "--workspace", "--file"},
							RequiredUsage:     "<--user|--repo|--workspace|--file <PATH>>",
						},
						{
							Summary: "Update a config file to unset the given option", Name: "unset",
							Alias:       "u",
							Description: "Update a config file to unset the given option",
							Args: []Arg{
								{Name: "NAME", Description: "", Required: true},
							},
							Flags: []Flag{
								{Name: "user", Description: "Target the user-level config", Value: "--user", ConflictingFlags: []string{"--repo", "--workspace", "--file"}},
								{Name: "repo", Description: "Target the repo-level config", Value: "--repo", ConflictingFlags: []string{"--user", "--workspace", "--file"}},
								{Name: "workspace", Description: "Target the workspace-level config", Value: "--workspace", ConflictingFlags: []string{"--user", "--repo", "--file"}},
								{Name: "file", Description: "Target the config file specified by the given path\n\nThe path must point to a valid configuration file location recognized by Jujutsu (such as a user/repo/workspace config, a file inside a `conf.d/` directory, or any file loaded via system configs, `$JJ_CONFIG`, or `--config-file`).\n\nUnlike the global `--config-file` option (which loads an extra config file when running commands), this option specifies which file to inspect, edit, or modify on disk.\n\nIf the file does not exist, commands like `set` and `edit` will create it and any missing parent directories.", Value: "--file", RequiresInput: true, InputType: "PATH", ConflictingFlags: []string{"--user", "--repo", "--workspace"}},
							},
							RequiredFlagGroup: []string{"--user", "--repo", "--workspace", "--file"},
							RequiredUsage:     "<--user|--repo|--workspace|--file <PATH>>",
						},
						{
							Summary: "Start an editor on a jj config file", Name: "edit",
							Alias:       "e",
							Description: "Start an editor on a jj config file.\n\nCreates the file if it doesn't already exist regardless of what the editor does.",
							Interactive: true,
							Flags: []Flag{
								{Name: "user", Description: "Target the user-level config", Value: "--user", ConflictingFlags: []string{"--repo", "--workspace", "--file"}},
								{Name: "repo", Description: "Target the repo-level config", Value: "--repo", ConflictingFlags: []string{"--user", "--workspace", "--file"}},
								{Name: "workspace", Description: "Target the workspace-level config", Value: "--workspace", ConflictingFlags: []string{"--user", "--repo", "--file"}},
								{Name: "file", Description: "Target the config file specified by the given path\n\nThe path must point to a valid configuration file location recognized by Jujutsu (such as a user/repo/workspace config, a file inside a `conf.d/` directory, or any file loaded via system configs, `$JJ_CONFIG`, or `--config-file`).\n\nUnlike the global `--config-file` option (which loads an extra config file when running commands), this option specifies which file to inspect, edit, or modify on disk.\n\nIf the file does not exist, commands like `set` and `edit` will create it and any missing parent directories.", Value: "--file", RequiresInput: true, InputType: "PATH", ConflictingFlags: []string{"--user", "--repo", "--workspace"}},
							},
							RequiredFlagGroup: []string{"--user", "--repo", "--workspace", "--file"},
							RequiredUsage:     "<--user|--repo|--workspace|--file <PATH>>",
						},
						{
							Summary: "Find and optionally delete repo and workspace config directories whose paths no longer exist", Name: "gc",
							Description: "Find and optionally delete repo and workspace config directories whose paths no longer exist",
							Flags:       []Flag{},
						},
					},
				},
			},
		},
	}
}

// loadGlobalFlags returns jj's global options — flags accepted by every jj
// command, which must precede the subcommand on the command line. Shown in
// the global-options modal (press "g"), independent of the categories tree.
func loadGlobalFlags() []Flag {
	// Order is jutsu-relevant usefulness, not jj's --help order: repo/state
	// targeting first, then overrides, config, debug, and finally the output
	// group. jj's --color is deliberately omitted: jutsu injects its own
	// --color=always for captured output (commands_exec.go), so a user
	// --color would duplicate the flag and jj rejects that.
	return []Flag{
		{Name: "repository", Description: "Path to repository to operate on\n\nBy default, Jujutsu searches for the closest .jj/ directory in an ancestor of the current working directory.", Value: "-R", RequiresInput: true, InputType: "REPOSITORY"},
		{Name: "at-operation", Description: "Operation to load the repo at\n\nOperation to load the repo at. By default, Jujutsu loads the repo at the most recent operation, or at the merge of the divergent operations if any.\n\nYou can use `--at-op=<operation ID>` to see what the repo looked like at an earlier operation. For example `jj --at-op=<operation ID> st` will show you what `jj st` would have shown you when the given operation had just finished. `--at-op=@` is pretty much the same as the default except that divergent operations will never be merged.\n\nUse `jj op log` to find the operation ID you want. Any unambiguous prefix of the operation ID is enough.\n\nWhen loading the repo at an earlier operation, the working copy will be ignored, as if `--ignore-working-copy` had been specified.", Value: "--at-operation", Alias: "at-op", RequiresInput: true, InputType: "AT_OPERATION"},
		{Name: "ignore-working-copy", Description: "Don't snapshot the working copy, and don't update it\n\nBy default, Jujutsu snapshots the working copy at the beginning of every command. The working copy is also updated at the end of the command, if the command modified the working-copy commit (`@`). If you want to avoid snapshotting the working copy and instead see a possibly stale working-copy commit, you can use `--ignore-working-copy`. This may be useful e.g. in a command prompt, especially if you have another process that commits the working copy.\n\nLoading the repository at a specific operation with `--at-operation` implies `--ignore-working-copy`.", Value: "--ignore-working-copy"},
		{Name: "ignore-immutable", Description: "Allow rewriting immutable commits\n\nBy default, Jujutsu prevents rewriting commits in the configured set of immutable commits. This option disables that check and lets you rewrite any commit but the root commit.\n\nThis option only affects the check. It does not affect the `immutable_heads()` revset or the `immutable` template keyword.", Value: "--ignore-immutable"},
		{Name: "no-integrate-operation", Description: "Run the command as usual but don't integrate any operations\n\nWhen this option is given, the operations will still be created as usual but they will not be integrated to the operation log. The working copy will also not be updated.\n\nThe command will print the resulting operation ID. You can pass that to e.g. `jj --at-op` to inspect the resulting repo state, or you can pass it to `jj op restore` to restore the repo to that state. You can also pass the ID to `jj op integrate` to integrate the operation.\n\nNote that this does *not* prevent side effects outside the repo. For example, `jj git push --no-integrate-operation` will still perform the push.", Value: "--no-integrate-operation"},
		{Name: "config", Description: "Additional configuration options (can be repeated)\n\nThe name should be specified as TOML dotted keys. The value should be specified as a TOML expression. If string value isn't enclosed by any TOML constructs (such as array notation), quotes can be omitted.", Value: "--config", RequiresInput: true, InputType: "NAME=VALUE"},
		{Name: "config-file", Description: "Additional configuration files (can be repeated)", Value: "--config-file", RequiresInput: true, InputType: "PATH"},
		{Name: "debug", Description: "Enable debug logging", Value: "--debug"},
		{Name: "quiet", Description: "Silence non-primary command output\n\nFor example, `jj file list` will still list files, but it won't tell you if the working copy was snapshotted or if descendants were rebased.\n\nWarnings and errors will still be printed.", Value: "--quiet"},
		{Name: "no-pager", Description: "Disable the pager", Value: "--no-pager"},
	}
}
