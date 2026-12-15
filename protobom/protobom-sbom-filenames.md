# Component Filenames

Checks that the SBOM records the **filename** of the software it describes and of its dependencies: the actual name of the file a component is delivered as, not its path.

**Fails** when any of them records no filename, or when the SBOM describes no software. The components at fault are listed in the `missing` output of each tenet.

**Two shapes are accepted**, as the formats differ in where they keep what is known about the file a component is delivered as. In CycloneDX it is recorded on the component itself. In SPDX 3 the file is an element of its own, tied to the package as its *distribution artifact* (`hasDistributionArtifact`). The policy passes when every component checked is in order one way or the other. On a CycloneDX component the filename is the property named by the context value `property`, by default `bsi:component:filename` of the [BSI taxonomy](https://github.com/BSI-Bund/tr-03183-cyclonedx-property-taxonomy), as the format has no field for it. In SPDX 3 it is the name of the distribution artifact. A component that is itself a file is in order when it has a name.

**Which components are checked** is set by two context values. `depth` says how many levels of dependencies below the software described are looked at: `1`, the default, stops at its direct dependencies, `0` checks the software alone and a negative value checks every component the SBOM lists. `includeFiles` adds the components that are files; by default only packages are checked.

The SBOM is read through [protobom](https://github.com/protobom/protobom). Reading a component's properties needs AMPEL v1.5.1 or newer.

## Overview

| Property | Value |
|----------|-------|
| **Type** | Policy |
| **ID** | `PROTOBOM-FILENAMES` |
| **Assert mode** | OR |
| **Tenets** | 2 |
| **Enforce** | ON |

## Context Values

| Name | Type | Required | Default |
|------|------|----------|---------|
| `depth` | int | no | `1` |
| `includeFiles` | bool | no | `false` |
| `property` | string | no | `bsi:component:filename` |

## Structure

```mermaid
flowchart TD
    subgraph inputs["Inputs"]
        A0["📄 https://cyclonedx.org/bom"]
        A1["📄 https://spdx.dev/Document"]
        A2["📄 https://spdx.dev/Document/v3"]
        C0["⚙️ depth: int = 1"]
        C1["⚙️ includeFiles: bool = false"]
        C2["⚙️ property: string = #quot;bsi:component:filename#quot;"]
    end
    P["🛡️ Component Filenames"]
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

**On pass:** The components checked record their filename

**On fail:** Components of the SBOM record no filename
**Guidance:** In CycloneDX, give each component listed in the `missing` output a property holding the name of the file it is delivered as: `bsi:component:filename`.

### Tenet: `artifact`

**Evaluation:**
```cel
size(outputs.missing) > 0 && outputs.missing.all(l, size(l) == 0)
```

**Outputs:**
- `missing`: `size(sboms) > 0 ? sboms[0].get_node_list().get_root_nodes().map(r, (int(conte...`

**On pass:** The components checked have a named distribution artifact

**On fail:** Components of the SBOM have no named distribution artifact
**Guidance:** In SPDX 3, tie each package listed in the `missing` output to the file it is delivered as, a `software_File` with a `name`, by a `hasDistributionArtifact` relationship.

