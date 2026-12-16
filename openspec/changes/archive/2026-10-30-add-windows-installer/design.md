## Context

See proposal.md for motivation. GoReleaser already builds Windows amd64 and arm64 ZIPs with `jutsu.exe` and publishes `checksums.txt`. The shell installer resolves GitHub's latest release or a pinned tag, verifies its archive, and installs a single executable. The documentation website is sourced from `docs/src/content/docs/installation.md`; `legacy-docs/` is retained historical content.

This design is needed for downloaded executable verification, persistent PATH changes, and compatibility across Windows PowerShell versions.

## Goals / Non-Goals

**Goals:** Use built-in PowerShell facilities and existing release assets; support Windows PowerShell 5.1 and PowerShell 7; preserve a working installation when verification or replacement fails.

**Non-Goals:** Install jj automatically, modify machine PATH or system execution policy, require elevation, add package-manager distribution, change runtime Windows support, or rewrite historical documentation.

## Decisions

### A standalone PowerShell installer

Add root-level `install.ps1` using built-in HTTP, SHA-256, and ZIP facilities. Use `Invoke-WebRequest -UseBasicParsing` where needed for 5.1 compatibility and terminating errors for failed operations. Detect the native OS architecture, including ARM64 with an emulated shell, rather than relying only on process bitness. Reject non-Windows and unsupported architectures.

Parameters are `-Version` (an exact release tag, such as `v1.2.3`) and `-InstallDir` (default `$env:LOCALAPPDATA\Programs\jutsu`). Validate tag inputs and required directory information before mutation. Without a version, query GitHub's latest-release endpoint and use its tag. Derive the ZIP name using GoReleaser's existing `jutsu_<version>_windows_<arch>.zip` convention.

Alternative: a package manager would require additional distribution maintenance and would not directly match the existing shell-script experience.

### Verify and stage before replacing

Download the ZIP and checksum manifest to a unique temporary directory. Require exactly one checksum entry matching the full archive filename, compare SHA-256, then extract and verify the expected executable. Stage replacement on the destination filesystem and use replacement semantics that preserve the existing executable if replacement is refused; never delete the working executable first. Clean temporary and staging files in `finally` blocks. A locked executable gets a close-and-retry error.

Alternative: downloading directly over the installed executable risks destroying the working copy on network or verification failure.

### Per-user PATH only

Update PATH after executable installation. Read the user scope independently of the merged process PATH, preserve its entries, compare destination paths case-insensitively with normalized trailing separators, and append only when absent. Update the current process separately. Report persistence failure with manual recovery instructions and a failing setup result while acknowledging that the executable was installed. Check for jj and warn with its official installation URL if absent.

Alternative: machine PATH requires elevation; updating only the process PATH would disappear when the shell closes. Use .NET environment APIs rather than `setx` to avoid truncation and accidental expansion.

### Document the quick command and a file-based alternative

Show `irm https://raw.githubusercontent.com/AliQ80/jutsu/main/install.ps1 | iex` as the Windows quick-install command. Also document downloading the script for inspection and file invocation with overrides. Explain execution-policy errors without recommending persistent system-wide policy changes; any documented temporary invocation must be explicit and scoped to the launched process. Support Windows PowerShell 5.1, so users do not need to install PowerShell 7 first.

Update the website's manual installation examples to use `jutsu.exe` and Windows user PATH setup, and source builds to use `go build -o jutsu.exe .` and `.\jutsu.exe`. Explain the Go binary directory on PATH. Keep Linux/macOS instructions intact and add both platform quick commands to README. No editing of `legacy-docs/` is required.

## Risks / Trade-offs

- Remote script execution trusts the repository endpoint → provide an inspectable file-based alternative; checksums verify archive integrity, not independent publisher authenticity.
- GitHub rate limits or unavailable release assets → clear terminating errors before installed files or PATH are changed.
- Windows locks running executables → preserve the existing file and instruct users to close Jutsu before retrying.
- ARM64 and PowerShell 5.1 compatibility can be missed on Linux → validate with Windows automation and explicitly record which native environments were exercised.
- Another `jutsu.exe` earlier on PATH can shadow the new installation → report the installation location and explain command-resolution checks in troubleshooting.

## Migration Plan

Add the installer and documentation together using the existing release contract. Validate against fixture ZIPs/checksum manifests and smoke-test a published release on Windows before calling the flow verified. The normal documentation workflow publishes the updated page when merged; this change does not itself authorize publishing. Rollback removes the new install guidance and script; users can remove the installed executable and its user PATH entry manually. No runtime or data migration is needed.
