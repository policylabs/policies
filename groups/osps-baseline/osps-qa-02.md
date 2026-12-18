# Software Dependencies Published

The project MUST provide a list of dependencies used in the software.

Checked with the `sbom/sbom-exists` policy, which requires an attested SBOM for the release.

## Overview

| Property | Value |
|----------|-------|
| **Type** | PolicyGroup |
| **ID** | `OSPS-QA-02` |
| **Blocks** | 1 |
| **Enforce** | ON |

## Structure

```mermaid
flowchart TD
    G["📂 OSPS-QA-02"]
    G --> G_B0["⚡ Block 1"]
    G_B0 --> G_B0_P0["🛡️ SBOM Available"]
```

## Block: `block-1` (assert: AND)

### SBOM Available

Checks that **an SBOM of the artifact is available**: an attestation with a software bill of materials whose subject is the artifact.

The SBOM can be in either format:

- [SPDX](https://spdx.dev), versions 2 and 3
- [CycloneDX](https://cyclonedx.org)

One is enough. The policy only looks for the attestation: what the SBOM lists is not read. The policies `sbom-has-versions`, `sbom-licenses-are-foss` and the `sbom-contains-*` ones build on it.

#### Overview

| Property | Value |
|----------|-------|
| **Type** | Policy |
| **ID** | `sbom-exists` |
| **Assert mode** | OR |
| **Tenets** | 2 |
| **Enforce** | ON |

#### Tenets

##### Tenet: `01-spdx`

**Attestation types:**
- `https://spdx.dev/Document`
- `https://spdx.dev/Document/v3`

**Evaluation:**
```cel
size(predicates) > 0
```

**On pass:** Found an attested SPDX SBOM of the artifact.

**On fail:** No attested SPDX SBOM of the artifact was found.
**Guidance:** Generate an SBOM of the artifact, in SPDX or CycloneDX, and publish it in an attestation whose subject is the artifact.

##### Tenet: `02-cyclonedx`

**Attestation types:**
- `https://cyclonedx.org/bom`

**Evaluation:**
```cel
size(predicates) > 0
```

**On pass:** Found an attested CycloneDX SBOM of the artifact.

**On fail:** No attested CycloneDX SBOM of the artifact was found.
**Guidance:** Generate an SBOM of the artifact, in SPDX or CycloneDX, and publish it in an attestation whose subject is the artifact.


