# SBOM Author

Checks that the SBOM names the **author of the SBOM data**: the entity that created the SBOM, which is not necessarily the author of the software it describes.

**Fails** when the SBOM names no author.

The SBOM is read through [protobom](https://github.com/protobom/protobom), so SPDX and CycloneDX documents are handled alike.

## Overview

| Property | Value |
|----------|-------|
| **Type** | Policy |
| **ID** | `PROTOBOM-AUTHOR` |
| **Assert mode** | AND |
| **Tenets** | 1 |
| **Enforce** | ON |

## Structure

```mermaid
flowchart TD
    subgraph inputs["Inputs"]
        A0["📄 https://cyclonedx.org/bom"]
        A1["📄 https://spdx.dev/Document"]
        A2["📄 https://spdx.dev/Document/v3"]
    end
    P["🛡️ SBOM Author"]
    inputs --> P
    P --> P_T0["📋 tenet-1"]
```

## Tenets

### Tenet: `tenet-1`

**Evaluation:**
```cel
size(outputs.authors) > 0
```

**Outputs:**
- `authors`: `size(sboms) > 0 ? sboms[0].get_authors() : []`

**On pass:** The SBOM names the author of its data

**On fail:** The SBOM names no author of its data
**Guidance:** Record who created the SBOM in its metadata: the creators of an SPDX document (`creationInfo.creators`, a `Person` or an `Organization`), or `metadata.authors` in CycloneDX.

