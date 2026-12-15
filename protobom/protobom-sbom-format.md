# SBOM Format and Version

Checks that the SBOM is written in **CycloneDX or SPDX**, in a version of the format that is **recent enough**.

**Fails** when the document is in neither format, or in a version older than the minimum set for its format.

The minimums are the context values `minCycloneDX` and `minSPDX`, as version numbers (`1.6`, `3.0.1`). Left empty, the default, any version of the format will do. BSI TR-03183-2 asks for CycloneDX 1.6 or SPDX 3.0.1, or higher.

The SBOM is read through [protobom](https://github.com/protobom/protobom), which only reads the versions of the formats it knows: a document in a version that was never released is not read at all.

## Overview

| Property | Value |
|----------|-------|
| **Type** | Policy |
| **ID** | `PROTOBOM-FORMAT` |
| **Assert mode** | AND |
| **Tenets** | 1 |
| **Enforce** | ON |

## Context Values

| Name | Type | Required | Default |
|------|------|----------|---------|
| `minCycloneDX` | string | no | `` |
| `minSPDX` | string | no | `` |

## Structure

```mermaid
flowchart TD
    subgraph inputs["Inputs"]
        A0["📄 https://cyclonedx.org/bom"]
        A1["📄 https://spdx.dev/Document"]
        A2["📄 https://spdx.dev/Document/v3"]
        C0["⚙️ minCycloneDX: string = #quot;#quot;"]
        C1["⚙️ minSPDX: string = #quot;#quot;"]
    end
    P["🛡️ SBOM Format and Version"]
    inputs --> P
    P --> P_T0["📋 tenet-1"]
```

## Tenets

### Tenet: `tenet-1`

**Evaluation:**
```cel
(outputs.format.startsWith('text/spdx') || outputs.format.startsWith('application/vnd.cyclonedx')) && (outputs.version[0] > outputs.minimum[0] || (outputs.version[0] == outputs.minimum[0] && (outputs.version[1] > outputs.minimum[1] || (outputs.version[1] == outputs.minimum[1] && outputs.version[2] >= outputs.minimum[2]))))
```

**Outputs:**
- `format`: `(size(sboms) > 0 ? sboms[0].get_metadata().source_data.format : '')`
- `minimum`: `((((size(sboms) > 0 ? sboms[0].get_metadata().source_data.format : '').contai...`
- `version`: `(((size(sboms) > 0 ? sboms[0].get_metadata().source_data.format : '').contain...`

**On pass:** The SBOM is in an accepted format and version: {{ .Outputs.format }}

**On fail:** The SBOM is not in an accepted format, or its version is older than the minimum
**Guidance:** Generate the SBOM as CycloneDX or SPDX, in the minimum version asked for or a newer one. The `format` output shows what the document was read as.

