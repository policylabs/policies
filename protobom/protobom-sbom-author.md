# SBOM Author

Checks that the SBOM names the **author of the SBOM data**: the entity that created the SBOM, which is not necessarily the author of the software it describes.

**Fails** when the SBOM names no author.

With the context value `requireContact` set, a name is not enough: at least one author has to carry an **email address or a URL**, its own or that of one of its contacts, as guidelines such as BSI TR-03183 ask. Reading an author's contact needs AMPEL v1.5.1 or newer.

The SBOM is read through [protobom](https://github.com/protobom/protobom), so SPDX and CycloneDX documents are handled alike: the author is a creator of an SPDX document and an author or the manufacturer of a CycloneDX one.

## Overview

| Property | Value |
|----------|-------|
| **Type** | Policy |
| **ID** | `PROTOBOM-AUTHOR` |
| **Assert mode** | AND |
| **Tenets** | 1 |
| **Enforce** | ON |

## Context Values

| Name | Type | Required | Default |
|------|------|----------|---------|
| `requireContact` | bool | no | `false` |

## Structure

```mermaid
flowchart TD
    subgraph inputs["Inputs"]
        A0["📄 https://cyclonedx.org/bom"]
        A1["📄 https://spdx.dev/Document"]
        A2["📄 https://spdx.dev/Document/v3"]
        C0["⚙️ requireContact: bool = false"]
    end
    P["🛡️ SBOM Author"]
    inputs --> P
    P --> P_T0["📋 tenet-1"]
```

## Tenets

### Tenet: `tenet-1`

**Evaluation:**
```cel
size(outputs.authors) > 0 && (!context.requireContact || outputs.reachable)
```

**Outputs:**
- `authors`: `size(sboms) > 0 ? sboms[0].get_authors() : []`
- `reachable`: `size(sboms) > 0 && context.requireContact && sboms[0].get_authors().exists(a,...`

**On pass:** The SBOM names the author of its data

**On fail:** The SBOM names no author of its data, or none that can be reached
**Guidance:** Record who created the SBOM in its metadata: the creators of an SPDX document (`creationInfo.creators`, a `Person` or an `Organization`), or `metadata.authors` or `metadata.manufacturer` in CycloneDX. Where a contact is required, give the author an email address or a URL: in SPDX, `Organization: ACME (sbom@acme.example)`; in CycloneDX, the manufacturer's `url` or a contact's `email`.

