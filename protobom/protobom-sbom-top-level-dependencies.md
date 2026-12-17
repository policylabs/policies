# Top-Level Dependencies

Checks that the SBOM goes **deep enough to find the rest of the dependency graph**: it lists direct dependencies of the software it describes, and each of them can be followed to its own dependencies.

A dependency can be followed when **any** of these holds:

- It carries a software identifier, such as a package URL (purl) or a CPE.
- It states where it can be downloaded. `NOASSERTION` and `NONE` are no location.
- The SBOM already lists its dependencies.

**Fails** when a direct dependency has none of them, when the software has no dependencies listed, or when the SBOM describes no software. The dependencies at fault are listed in the `missing` output. An SBOM cannot say through protobom that software has no dependencies, so software that truly has none fails this check.

**What it cannot tell** is whether a direct dependency was left out: that takes looking at the software, and this policy reads the SBOM alone.

Only packages are looked at, not files. The SBOM is read through [protobom](https://github.com/protobom/protobom), so SPDX and CycloneDX documents are handled alike.

## Overview

| Property | Value |
|----------|-------|
| **Type** | Policy |
| **ID** | `PROTOBOM-TOP-LEVEL-DEPENDENCIES` |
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
    P["🛡️ Top-Level Dependencies"]
    inputs --> P
    P --> P_T0["📋 tenet-1"]
```

## Tenets

### Tenet: `tenet-1`

**Evaluation:**
```cel
size(outputs.counts) > 0 && outputs.counts.all(c, c > 0) && outputs.missing.all(l, size(l) == 0)
```

**Outputs:**
- `counts`: `size(sboms) > 0 ? sboms[0].get_node_list().get_root_nodes().map(r, size(sboms...`
- `missing`: `size(sboms) > 0 ? sboms[0].get_node_list().get_root_nodes().map(r, sboms[0].g...`

**On pass:** The direct dependencies are listed and each can be followed to its own

**On fail:** The SBOM does not list direct dependencies that can all be followed to their own
**Guidance:** List the direct dependencies of the software. Give each one in the `missing` output an identifier, such as a package URL, or its download location, or list its dependencies too.

