# Component Versions

Checks that the SBOM records the **version** of the software it describes and of its dependencies: the identifier its supplier uses to tell one delivery of the software from another.

**Fails** when any of them has no version, or when the SBOM describes no software. The components at fault are listed in the `missing` output.

**Which components are checked** is set by two context values. `depth` says how many levels of dependencies below the software described are looked at: `1`, the default, stops at its direct dependencies, `0` checks the software alone and a negative value checks every component the SBOM lists. `includeFiles` adds the components that are files; by default only packages are checked.

The SBOM is read through [protobom](https://github.com/protobom/protobom), so SPDX and CycloneDX documents are handled alike.

## Overview

| Property | Value |
|----------|-------|
| **Type** | Policy |
| **ID** | `PROTOBOM-SBOM-VERSIONS` |
| **Assert mode** | AND |
| **Tenets** | 1 |
| **Enforce** | ON |

## Context Values

| Name | Type | Required | Default |
|------|------|----------|---------|
| `depth` | int | no | `1` |
| `includeFiles` | bool | no | `false` |

## Structure

```mermaid
flowchart TD
    subgraph inputs["Inputs"]
        A0["📄 https://cyclonedx.org/bom"]
        A1["📄 https://spdx.dev/Document"]
        A2["📄 https://spdx.dev/Document/v3"]
        C0["⚙️ depth: int = 1"]
        C1["⚙️ includeFiles: bool = false"]
    end
    P["🛡️ Component Versions"]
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
- `missing`: `size(sboms) > 0 ? sboms[0].get_node_list().get_root_nodes().map(r, (int(conte...`

**On pass:** The software described and its direct dependencies have a version

**On fail:** Components of the SBOM have no version
**Guidance:** Record the version of each component listed in the `missing` output, as its supplier states it: `versionInfo` of an SPDX package, or the `version` of a CycloneDX component.

