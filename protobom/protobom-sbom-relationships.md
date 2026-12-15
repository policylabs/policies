# Dependency Relationships

Checks that the SBOM records **what the software it describes includes**: every top-level component has at least one relationship to another component.

**Fails** when a top-level component has none, or when the SBOM describes no software.

An SBOM cannot say through protobom that a component has no dependencies, so software that truly has none fails this check.

The SBOM is read through [protobom](https://github.com/protobom/protobom), so SPDX and CycloneDX documents are handled alike.

## Overview

| Property | Value |
|----------|-------|
| **Type** | Policy |
| **ID** | `PROTOBOM-RELATIONSHIPS` |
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
    P["🛡️ Dependency Relationships"]
    inputs --> P
    P --> P_T0["📋 tenet-1"]
```

## Tenets

### Tenet: `tenet-1`

**Evaluation:**
```cel
size(outputs.edges) > 0 && outputs.edges.all(e, e > 0)
```

**Outputs:**
- `edges`: `size(sboms) > 0 ? sboms[0].get_node_list().get_root_nodes().map(r, size(sboms...`

**On pass:** The software described records its dependency relationships

**On fail:** The software described records no dependency relationships
**Guidance:** List the direct dependencies of the software and relate them to it: a `DEPENDS_ON` or `CONTAINS` relationship in SPDX, or an entry of the `dependencies` graph in CycloneDX.

