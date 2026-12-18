# Restrict Collaborator Permissions

The project's version control system MUST restrict collaborator permissions to the lowest available privileges by default.

Checked through the attested GitHub organization data with the `snappy/org-exists` policy.

The evidence is about the organization, not the commit. The group gets from the commit to it in one of two ways, and either is enough: the repository named in the commit's [SLSA source provenance](https://github.com/slsa-framework/source-tool), or the one named in its SPDX SBOM, as the reference to the repository of the package the SBOM describes.

## Overview

| Property | Value |
|----------|-------|
| **Type** | PolicyGroup |
| **ID** | `OSPS-AC-02` |
| **Blocks** | 1 |
| **Enforce** | ON |

## Structure

```mermaid
flowchart TD
    G["📂 OSPS-AC-02"]
    G --> G_B0{"⚡ Block 1<br/>ANY policy passing suffices"}
    G_B0 --> G_B0_P0["🛡️ Organization Data Available"]
    G_B0 --> G_B0_P1["🛡️ Organization Data Available"]
```

## Block: `block-1` (assert: OR)

### Organization Data Available

Checks that **attested data about the GitHub organization of the project is available**: a [snappy](https://github.com/carabiner-dev/snappy) snapshot of the organization's settings.

The policy only looks for the attestation and reads nothing in it. It is the first link of the policies that go from a repository to its organization, and those that read the settings of the organization build on it.

#### Overview

| Property | Value |
|----------|-------|
| **Type** | Policy |
| **ID** | `SNAPPY-ORG-EXISTS` |
| **Assert mode** | AND |
| **Tenets** | 1 |
| **Enforce** | ON |

#### Tenets

##### Tenet: `01`

**Attestation types:**
- `http://github.com/carabiner-dev/snappy/specs/github/org.yaml`
- `http://github.com/carabiner-dev/snappy/specs/org.yaml`

**Evaluation:**
```cel
size(predicates) > 0
```

**On pass:** Found an attested snapshot of the GitHub organization.

**On fail:** No attested snapshot of the GitHub organization was found.
**Guidance:** Take a snapshot of the organization with snappy (the github/org spec) and publish it in an attestation.

### Organization Data Available

Checks that **attested data about the GitHub organization of the project is available**: a [snappy](https://github.com/carabiner-dev/snappy) snapshot of the organization's settings.

The policy only looks for the attestation and reads nothing in it. It is the first link of the policies that go from a repository to its organization, and those that read the settings of the organization build on it.

#### Overview

| Property | Value |
|----------|-------|
| **Type** | Policy |
| **ID** | `SNAPPY-ORG-EXISTS-SBOM` |
| **Assert mode** | AND |
| **Tenets** | 1 |
| **Enforce** | ON |

#### Tenets

##### Tenet: `01`

**Attestation types:**
- `http://github.com/carabiner-dev/snappy/specs/github/org.yaml`
- `http://github.com/carabiner-dev/snappy/specs/org.yaml`

**Evaluation:**
```cel
size(predicates) > 0
```

**On pass:** Found an attested snapshot of the GitHub organization.

**On fail:** No attested snapshot of the GitHub organization was found.
**Guidance:** Take a snapshot of the organization with snappy (the github/org spec) and publish it in an attestation.


