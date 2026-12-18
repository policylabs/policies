# Public Discussion Mechanisms

The project MUST have one or more mechanisms for public discussions about proposed changes and usage obstacles.

Checked through the attested repository data with the `snappy/repo-issues` policy, which requires issues to be enabled.

The evidence is about the repository, not the commit. The group gets from the commit to it in one of two ways, and either is enough: the repository named in the commit's [SLSA source provenance](https://github.com/slsa-framework/source-tool), or the one named in its SPDX SBOM, as the reference to the repository of the package the SBOM describes.

## Overview

| Property | Value |
|----------|-------|
| **Type** | PolicyGroup |
| **ID** | `OSPS-GV-02` |
| **Blocks** | 1 |
| **Enforce** | ON |

## Structure

```mermaid
flowchart TD
    G["📂 OSPS-GV-02"]
    G --> G_B0{"⚡ Block 1<br/>ANY policy passing suffices"}
    G_B0 --> G_B0_P0["🛡️ Issues Enabled"]
    G_B0 --> G_B0_P1["🛡️ Issues Enabled"]
```

## Block: `block-1` (assert: OR)

### Issues Enabled

Checks that the **repository takes issues**, by reading the settings of the repository attested in a [snappy](https://github.com/carabiner-dev/snappy) snapshot.

The policy passes when the issues feature of the repository is enabled (`has_issues`), and fails when it is off or when there is no snapshot of the repository.

#### Overview

| Property | Value |
|----------|-------|
| **Type** | Policy |
| **ID** | `SNAPPY-REPO-HAS-ISSUES` |
| **Assert mode** | AND |
| **Tenets** | 2 |
| **Enforce** | ON |

#### Tenets

##### Tenet: `00`

**Attestation types:**
- `http://github.com/carabiner-dev/snappy/specs/github/repo.yaml`
- `http://github.com/carabiner-dev/snappy/specs/repo.yaml`

**Evaluation:**
```cel
size(predicates) > 0
```

**On pass:** Found an attested snapshot of the repository.

**On fail:** No attested snapshot of the repository was found.
**Guidance:** Take a snapshot of the repository with snappy (the github/repo spec) and publish it in an attestation.

##### Tenet: `01`

**Attestation types:**
- `http://github.com/carabiner-dev/snappy/specs/github/repo.yaml`
- `http://github.com/carabiner-dev/snappy/specs/repo.yaml`

**Evaluation:**
```cel
outputs["issues"]
```

**Outputs:**
- `issues`: `has(predicates[0].data.values.has_issues) ? predicates[0].data.values.has_iss...`

**On pass:** Issues are enabled in the repository.

**On fail:** Issues are not enabled in the repository.
**Guidance:** Turn on Issues in the settings of the repository, under Features.

### Issues Enabled

Checks that the **repository takes issues**, by reading the settings of the repository attested in a [snappy](https://github.com/carabiner-dev/snappy) snapshot.

The policy passes when the issues feature of the repository is enabled (`has_issues`), and fails when it is off or when there is no snapshot of the repository.

#### Overview

| Property | Value |
|----------|-------|
| **Type** | Policy |
| **ID** | `SNAPPY-REPO-HAS-ISSUES-SBOM` |
| **Assert mode** | AND |
| **Tenets** | 2 |
| **Enforce** | ON |

#### Tenets

##### Tenet: `00`

**Attestation types:**
- `http://github.com/carabiner-dev/snappy/specs/github/repo.yaml`
- `http://github.com/carabiner-dev/snappy/specs/repo.yaml`

**Evaluation:**
```cel
size(predicates) > 0
```

**On pass:** Found an attested snapshot of the repository.

**On fail:** No attested snapshot of the repository was found.
**Guidance:** Take a snapshot of the repository with snappy (the github/repo spec) and publish it in an attestation.

##### Tenet: `01`

**Attestation types:**
- `http://github.com/carabiner-dev/snappy/specs/github/repo.yaml`
- `http://github.com/carabiner-dev/snappy/specs/repo.yaml`

**Evaluation:**
```cel
outputs["issues"]
```

**Outputs:**
- `issues`: `has(predicates[0].data.values.has_issues) ? predicates[0].data.values.has_iss...`

**On pass:** Issues are enabled in the repository.

**On fail:** Issues are not enabled in the repository.
**Guidance:** Turn on Issues in the settings of the repository, under Features.


