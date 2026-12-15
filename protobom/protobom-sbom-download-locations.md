# Deployable Component Locations

Checks that the SBOM says **where the deployable form** of the software it describes and of its dependencies can be had: a URI that points directly at the file a component is delivered as.

**Fails** when any of them states no such location, or when the SBOM describes no software. The components at fault are listed in the `missing` output of each tenet.

**Two shapes are accepted**, as the formats differ. A component states the location itself: the download location of an SPDX package, or the `distribution` external reference of a CycloneDX component. Or, in SPDX 3, the file is an element of its own, tied to the package as its *distribution artifact*, and carries the location. The policy passes when every component checked is in order one way or the other. A location of `NOASSERTION` or `NONE` is none.

Not every component can be downloaded, and guidelines such as BSI TR-03183 ask for the location only where it exists: a set would usually make this check advisory.

**Which components are checked** is set by two context values. `depth` says how many levels of dependencies below the software described are looked at: `1`, the default, stops at its direct dependencies, `0` checks the software alone and a negative value checks every component the SBOM lists. `includeFiles` adds the components that are files; by default only packages are checked.

The SBOM is read through [protobom](https://github.com/protobom/protobom). Reading a distribution artifact's references needs AMPEL v1.5.1 or newer.

## Overview

| Property | Value |
|----------|-------|
| **Type** | Policy |
| **ID** | `PROTOBOM-DOWNLOAD-LOCATIONS` |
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
    P["🛡️ Deployable Component Locations"]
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

**On pass:** The components checked state where they can be downloaded

**On fail:** Components of the SBOM do not state where they can be downloaded
**Guidance:** Give each component listed in the `missing` output the location of the file it is delivered as: the download location of an SPDX package, or an external reference of type `distribution` on a CycloneDX component.

### Tenet: `artifact`

**Evaluation:**
```cel
size(outputs.missing) > 0 && outputs.missing.all(l, size(l) == 0)
```

**Outputs:**
- `missing`: `size(sboms) > 0 ? sboms[0].get_node_list().get_root_nodes().map(r, (int(conte...`

**On pass:** The components checked have a distribution artifact that states its location

**On fail:** Components of the SBOM have no distribution artifact that states its location
**Guidance:** In SPDX 3, tie each package listed in the `missing` output to the file it is delivered as by a `hasDistributionArtifact` relationship, and give that file an external reference of type `binaryArtifact`.

