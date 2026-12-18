# SBOM Available

Checks that **an SBOM of the artifact is available**: an attestation with a software bill of materials whose subject is the artifact.

The SBOM can be in either format:

- [SPDX](https://spdx.dev), versions 2 and 3
- [CycloneDX](https://cyclonedx.org)

One is enough. The policy only looks for the attestation: what the SBOM lists is not read. The policies `sbom-has-versions`, `sbom-licenses-are-foss` and the `sbom-contains-*` ones build on it.

## Overview

| Property | Value |
|----------|-------|
| **Type** | Policy |
| **ID** | `sbom-exists` |
| **Assert mode** | OR |
| **Tenets** | 2 |
| **Enforce** | ON |

## Structure

```mermaid
flowchart TD
    subgraph inputs["Inputs"]
        A0["📄 https://cyclonedx.org/bom"]
        A1["📄 https://spdx.dev/Document"]
        A2["📄 https://spdx.dev/Document/v3"]
    end
    P["🛡️ SBOM Available"]
    inputs --> P
    P --> P_M{"ANY tenet passing suffices"}
    P_M --> P_T0["📋 01-spdx<br/>spdx.dev/Document, spdx.dev/Document/v3"]
    P_M --> P_T1["📋 02-cyclonedx<br/>cyclonedx.org/bom"]
```

## Tenets

### Tenet: `01-spdx`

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

### Tenet: `02-cyclonedx`

**Attestation types:**
- `https://cyclonedx.org/bom`

**Evaluation:**
```cel
size(predicates) > 0
```

**On pass:** Found an attested CycloneDX SBOM of the artifact.

**On fail:** No attested CycloneDX SBOM of the artifact was found.
**Guidance:** Generate an SBOM of the artifact, in SPDX or CycloneDX, and publish it in an attestation whose subject is the artifact.

