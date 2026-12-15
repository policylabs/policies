# Component Licenses

Checks that the SBOM carries **license information** for the software it describes and for its dependencies.

**Fails** when any of them carries none, or when the SBOM describes no software. The components at fault are listed in the `missing` output.

Either the declared licenses or the concluded license will do. A statement that the license is not known (the `NOASSERTION` of SPDX) **counts as license information**: guidelines such as the CISA minimum elements ask that what is unknown be said so and not left out. To ask for a licence that is known, see `PROTOBOM-CONCLUDED-LICENSES` and `PROTOBOM-DECLARED-LICENSES`.

This policy only checks that license data is there. To check that the licenses are OSI or FSF approved, pair it with `sbom-licenses-are-foss`.

**Which components are checked** is set by two context values. `depth` says how many levels of dependencies below the software described are looked at: `1`, the default, stops at its direct dependencies, `0` checks the software alone and a negative value checks every component the SBOM lists. `includeFiles` adds the components that are files; by default only packages are checked.

The SBOM is read through [protobom](https://github.com/protobom/protobom), so SPDX and CycloneDX documents are handled alike.

## Overview

| Property | Value |
|----------|-------|
| **Type** | Policy |
| **ID** | `PROTOBOM-SBOM-LICENSES` |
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
    P["🛡️ Component Licenses"]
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

**On pass:** The components checked carry license information

**On fail:** Components of the SBOM carry no license information
**Guidance:** Give each component listed in the `missing` output its license as an SPDX identifier or expression, or state that it is not known.

