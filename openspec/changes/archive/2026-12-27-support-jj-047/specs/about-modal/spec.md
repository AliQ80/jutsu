# about-modal

## MODIFIED Requirements

### Requirement: The about modal explains the jj status

The about modal SHALL show the installed jj version and state in words whether it works with Jutsu. When it does not match, the modal SHALL name the supported version and say whether the installed one is older or newer.

#### Scenario: jj matches

- **WHEN** the installed version is 0.47.0 or 0.47.1
- **THEN** the modal shows that version and says that it works with Jutsu

#### Scenario: jj is newer

- **WHEN** the installed version is 0.48.0
- **THEN** the modal shows `0.48.0` and says that it is newer than the supported 0.47.1

#### Scenario: jj is older

- **WHEN** the installed version is 0.46.0
- **THEN** the modal shows `0.46.0` and says that it is older than the supported 0.47.1

#### Scenario: jj version is unknown

- **WHEN** the installed version is unknown
- **THEN** the modal says that the jj version was not found and names the supported version
