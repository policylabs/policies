# SBOM Timestamp

Checks that the SBOM records its **timestamp**: the date and time its data was assembled.

**Fails** when the SBOM carries no timestamp.

The SBOM is read through [protobom](https://github.com/protobom/protobom), so SPDX and CycloneDX documents are handled alike.

## Overview

| Property | Value |
|----------|-------|
| **Type** | Policy |
| **ID** | `PROTOBOM-TIMESTAMP` |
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
    P["🛡️ SBOM Timestamp"]
    inputs --> P
    P --> P_T0["📋 tenet-1"]
```

## Tenets

### Tenet: `tenet-1`

**Evaluation:**
```cel
outputs.date > 0
```

**Outputs:**
- `date`: `size(sboms) > 0 ? int(sboms[0].get_metadata().date) : 0`

**On pass:** The SBOM records when it was created

**On fail:** The SBOM does not record when it was created
**Guidance:** Record the date and time the SBOM was generated in its metadata: `creationInfo.created` in SPDX, or `metadata.timestamp` in CycloneDX.

