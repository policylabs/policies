# Component Identifiers

Checks that the software the SBOM describes carries at least one **software identifier**, such as a package URL (purl) or a CPE.

Software does not always have one, so the policy is **advisory**: when a top-level component has none, or the SBOM describes no software, it fails softly. A set that requires the identifier turns enforcement on.

The identifiers of its dependencies are checked by `PROTOBOM-DEPENDENCY-IDENTIFIERS`.

The SBOM is read through [protobom](https://github.com/protobom/protobom), so SPDX and CycloneDX documents are handled alike.

## Overview

| Property | Value |
|----------|-------|
| **Type** | Policy |
| **ID** | `PROTOBOM-IDENTIFIERS` |
| **Assert mode** | AND |
| **Tenets** | 1 |
| **Enforce** | OFF |

## Structure

```mermaid
flowchart TD
    subgraph inputs["Inputs"]
        A0["📄 https://cyclonedx.org/bom"]
        A1["📄 https://spdx.dev/Document"]
        A2["📄 https://spdx.dev/Document/v3"]
    end
    P["🛡️ Component Identifiers"]
    inputs --> P
    P --> P_T0["📋 tenet-1"]
```

## Tenets

### Tenet: `tenet-1`

**Evaluation:**
```cel
size(outputs.missing) > 0 && outputs.missing.all(l, size(l) == 0)
```

**Outputs:**
- `missing`: `size(sboms) > 0 ? sboms[0].get_node_list().get_root_nodes().map(r, sboms[0].g...`

**On pass:** The software described carries a software identifier

**On fail:** The software described carries no software identifier
**Guidance:** Give the software the SBOM describes an identifier others can look it up by, such as a package URL (purl) or a CPE: an external reference (`externalRefs`) of an SPDX package, or the `purl` or `cpe` of a CycloneDX component.

