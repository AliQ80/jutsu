## Why

Windows release binaries already exist, but users must install them manually and the website's setup examples use Unix commands. A native PowerShell installer will give Windows users the same quick-install experience offered on Linux and macOS.

## What Changes

- Add `install.ps1` for per-user Windows installation from existing GitHub release ZIPs, supporting amd64 and arm64, checksum verification, version selection, and a custom destination.
- Configure the user's PATH without administrator privileges and support upgrades by rerunning the installer.
- Document Windows quick installation, upgrades, manual ZIP installation, source builds, and prerequisites on the documentation website.
- Show Windows and Linux/macOS quick-install commands in the README.
- Keep manual downloads and Go installation available; package-manager manifests and MSI packaging are outside this change.

## Capabilities

### New Capabilities
- `windows-installation`: Native PowerShell installation, release verification, per-user PATH setup, and repeatable upgrades.

### Modified Capabilities
- `documentation-site`: Provide Windows-specific installation and maintenance instructions alongside existing platform guidance.

## Impact

- New root-level `install.ps1`; existing release ZIPs and `checksums.txt` remain the distribution format.
- Updates to `README.md` and `docs/src/content/docs/installation.md`.
- Windows installer checks and validation; no changes to Jutsu's runtime behavior or the Unix installer.
