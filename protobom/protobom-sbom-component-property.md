# Component Property

Checks that the SBOM states a **property** of the software it describes and of its dependencies: one of the facts about the file a component is delivered as that the formats have no field for, such as whether it is executable, an archive or a structured file.

The property is named by the context value `property`, which has to be set: `bsi:component:executable`, `bsi:component:archive` or `bsi:component:structured` of the [BSI taxonomy](https://github.com/BSI-Bund/tr-03183-cyclonedx-property-taxonomy), or any other. The context value `values` lists the values it may take, separated by commas; left empty, any value will do.

**Fails** when any of the components states no such property or a value that is not allowed, or when the SBOM describes no software. The components at fault are listed in the `missing` output of each tenet.

**Two shapes are accepted**, as the formats differ in where they keep what is known about the file a component is delivered as. In CycloneDX it is recorded on the component itself. In SPDX 3 the file is an element of its own, tied to the package as its *distribution artifact* (`hasDistributionArtifact`). The policy passes when every component checked is in order one way or the other. On a CycloneDX component the property is one of its `properties`. In SPDX 3 these facts are purposes of the distribution artifact (`software_additionalPurpose`), which are listed when they hold and left out when they do not: **nothing there tells a component that is not executable from one that does not say**. So for SPDX 3 the policy can only check that the component has a distribution artifact to carry them.

**Which components are checked** is set by two context values. `depth` says how many levels of dependencies below the software described are looked at: `1`, the default, stops at its direct dependencies, `0` checks the software alone and a negative value checks every component the SBOM lists. `includeFiles` adds the components that are files; by default only packages are checked.

The SBOM is read through [protobom](https://github.com/protobom/protobom). Reading a component's properties needs AMPEL v1.5.1 or newer.

## Overview

| Property | Value |
|----------|-------|
| **Type** | Policy |
| **ID** | `PROTOBOM-COMPONENT-PROPERTY` |
| **Assert mode** | OR |
| **Tenets** | 2 |
| **Enforce** | ON |

## Context Values

| Name | Type | Required | Default |
|------|------|----------|---------|
| `depth` | int | no | `1` |
| `includeFiles` | bool | no | `false` |
| `property` | string | **yes** |  |
| `values` | string | no | `` |

## Structure

```mermaid
flowchart TD
    subgraph inputs["Inputs"]
        A0["📄 https://cyclonedx.org/bom"]
        A1["📄 https://spdx.dev/Document"]
        A2["📄 https://spdx.dev/Document/v3"]
        C0["⚙️ depth: int = 1"]
        C1["⚙️ includeFiles: bool = false"]
        C2["⚙️ property: string (required)"]
        C3["⚙️ values: string = #quot;#quot;"]
    end
    P["🛡️ Component Property"]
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

**On pass:** The components checked state the property

**On fail:** Components of the SBOM do not state the property, or state a value that is not allowed
**Guidance:** In CycloneDX, give each component listed in the `missing` output the property with one of its allowed values, in `properties`.

### Tenet: `artifact`

**Evaluation:**
```cel
size(outputs.missing) > 0 && outputs.missing.all(l, size(l) == 0)
```

**Outputs:**
- `missing`: `size(sboms) > 0 ? sboms[0].get_node_list().get_root_nodes().map(r, (int(conte...`

**On pass:** The components checked have a distribution artifact to carry the property

**On fail:** Components of the SBOM have no distribution artifact
**Guidance:** In SPDX 3, tie each package listed in the `missing` output to the file it is delivered as by a `hasDistributionArtifact` relationship, and list what holds of the file in its `software_additionalPurpose`.

