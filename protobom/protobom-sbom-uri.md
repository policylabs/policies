# SBOM URI

Checks that the SBOM carries an **identifier of its own**: a URI by which the document can be named from elsewhere, another SBOM included.

**Fails** when the document has none.

It is the `serialNumber` of a CycloneDX document, the namespace of an SPDX 2 document and the `spdxId` of the `SpdxDocument` element in SPDX 3.

The SBOM is read through [protobom](https://github.com/protobom/protobom), so SPDX and CycloneDX documents are handled alike.

## Overview

| Property | Value |
|----------|-------|
| **Type** | Policy |
| **ID** | `PROTOBOM-URI` |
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
    P["🛡️ SBOM URI"]
    inputs --> P
    P --> P_T0["📋 tenet-1"]
```

## Tenets

### Tenet: `tenet-1`

**Evaluation:**
```cel
outputs.uri != ''
```

**Outputs:**
- `uri`: `size(sboms) > 0 ? sboms[0].get_metadata().id : ''`

**On pass:** The SBOM carries its URI: {{ .Outputs.uri }}

**On fail:** The SBOM carries no URI of its own
**Guidance:** Give the document an identifier: a `serialNumber` in CycloneDX (`urn:uuid:...`), a document namespace in SPDX 2, the `spdxId` of the `SpdxDocument` in SPDX 3.

