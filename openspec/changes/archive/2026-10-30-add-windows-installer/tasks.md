## 1. PowerShell installer

- [x] 1.1 Add `install.ps1` with Windows PowerShell 5.1/PowerShell 7 compatibility, native amd64/arm64 detection, unsupported-target errors, and validated `-Version`/`-InstallDir` parameters.
- [x] 1.2 Resolve latest or pinned release assets, download ZIP and checksums to temporary storage, require a unique exact checksum match, verify SHA-256, and validate the extracted executable.
- [x] 1.3 Install through staged replacement that preserves an existing executable on failure; clean temporary files and report locked-file and unwritable-directory errors clearly.
- [x] 1.4 Update user and current-process PATH without duplicate destination entries or loss of existing entries; report partial PATH setup failures, installed location/version, and missing-jj guidance.

## 2. Installer validation

- [x] 2.1 Add fixture-based Windows installer checks for latest/pinned resolution, architecture selection including an emulated ARM64 shell, custom paths with spaces, initial installation, and repeat upgrades.
- [x] 2.2 Cover checksum mismatch/missing/duplicate entries, download failure, missing executable, unsupported targets, locked replacement, PATH preservation/deduplication/persistence failure, missing jj, and cleanup on success/failure.
- [x] 2.3 Integrate isolated installer checks into Windows CI for Windows PowerShell 5.1 and PowerShell 7, keeping network and persistent user-environment changes out of fixture tests.

## 3. Website and README

- [x] 3.1 Add Windows quick installation and file-based invocation with parameter overrides to the website installation page; explain prerequisites, install location, current/future PATH behavior, and upgrades.
- [x] 3.2 Provide Windows-native ZIP setup and source-build commands, Go binary PATH instructions, and troubleshooting for execution policy, locked executables, PATH setup, and shadowed commands; retain Linux/macOS instructions.
- [x] 3.3 Update README installation guidance with labeled Linux/macOS and Windows quick-install commands and the website link.

## 4. Final verification

- [ ] 4.1 Run the Windows installer checks in both supported PowerShell versions and smoke-test installing and rerunning against a published release on Windows; record tested architectures and any unverified native ARM64 coverage explicitly.
- [x] 4.2 Build the documentation site and check rendered platform commands, links, and examples against the implemented installer parameters and behavior.
