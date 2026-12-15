# Component Source Locations

Checks that the SBOM says **where the source code** of the software it describes and of its dependencies is: a URI of the source the component was built from, the version used in its repository or, failing that, the repository itself.

**Fails** when any of them states no such location, or when the SBOM describes no software. The components at fault are listed in the `missing` output of each tenet.

**Two shapes are accepted**, as the formats differ. In CycloneDX the location is an external reference of the component: its source distribution or its version control system. In SPDX 3 the source is an element of its own that *generates* the package (`generates`) and carries the location as an external reference. The policy passes when every component checked is in order one way or the other.

Not every component has source code to point at, and guidelines such as BSI TR-03183 ask for the location only where it exists: a set would usually make this check advisory.

**Which components are checked** is set by two context values. `depth` says how many levels of dependencies below the software described are looked at: `1`, the default, stops at its direct dependencies, `0` checks the software alone and a negative value checks every component the SBOM lists. `includeFiles` adds the components that are files; by default only packages are checked.

The SBOM is read through [protobom](https://github.com/protobom/protobom). Reading a component's references needs AMPEL v1.5.1 or newer.

## Overview

| Property | Value |
|----------|-------|
| **Type** | Policy |
| **ID** | `PROTOBOM-SOURCE-LOCATIONS` |
| **Assert mode** | OR |
| **Tenets** | 2 |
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
    P["🛡️ Component Source Locations"]
    inputs --> P
    P --> P_M{"ANY tenet passing suffices"}
    P_M --> P_T0["📋 component"]
    P_M --> P_T1["📋 artifact"]
```

## Tenets

### Tenet: `component`

**Evaluation:**
```cel
size(outputs.missing) > 0 && outputs.missing.all(l, size(l) == 0)
```

**Outputs:**
- `missing`: `size(sboms) > 0 ? sboms[0].get_node_list().get_root_nodes().map(r, (int(conte...`

**On pass:** The components checked reference their source code

**On fail:** Components of the SBOM reference no source code
**Guidance:** In CycloneDX, give each component listed in the `missing` output an external reference of type `source-distribution` to the source it was built from, or one of type `vcs` to its repository.

### Tenet: `artifact`

**Evaluation:**
```cel
size(outputs.missing) > 0 && outputs.missing.all(l, size(l) == 0)
```

**Outputs:**
- `missing`: `size(sboms) > 0 ? sboms[0].get_node_list().get_root_nodes().map(r, (int(conte...`

**On pass:** The components checked are generated from a source that states its location

**On fail:** Components of the SBOM are generated from no source that states its location
**Guidance:** In SPDX 3, describe the source of each package listed in the `missing` output as an element with an external reference of type `sourceArtifact`, tied to the package by a `generates` relationship.

