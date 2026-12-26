# Spec Delta

## MODIFIED Requirements

### Requirement: The supported-version indicator identifies jj 0.46.0

Jutsu SHALL use jj 0.46.0 as its compatibility target. The jj status mark SHALL be a green `●` when the installed major and minor version match the target, a red `▲` when they do not, and a grey `●` when the installed version is unknown or cannot be read.

#### Scenario: User runs Jutsu with jj 0.46.0
- **WHEN** Jutsu reads `jj --version` and the reported version is 0.46.0
- **THEN** the compatibility indicator treats the installed version as the exact supported release and shows a green `●`

#### Scenario: Only the patch version differs
- **WHEN** the installed version is 0.46.1
- **THEN** the indicator shows a green `●`

#### Scenario: Installed jj is newer or older
- **WHEN** the installed version is 0.47.1 or 0.45.0
- **THEN** the indicator shows a red `▲`

#### Scenario: Installed version is unknown
- **WHEN** jj cannot be run, its version has not been read yet, or its reply has no readable version
- **THEN** the indicator shows a grey `●`
