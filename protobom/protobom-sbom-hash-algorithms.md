# Component Hash Algorithms

Checks that the hashes of the software the SBOM describes and of its dependencies say **which algorithm** produced them, so they can be computed again.

**Fails** when any of them carries no hash, or one of an algorithm that is not recognized, or when the SBOM describes no software. The components at fault are listed in the `missing` output.

protobom normalizes the names of the algorithms when it reads the SBOM: a hash of an algorithm it does not know is read as `UNKNOWN`.

**Two shapes are accepted**, as the formats differ in where they keep the hash of the file a component is delivered as. The hashes are the component's own or, where it has none, those of its external references, as CycloneDX may record them. Or, in SPDX 3, they are those of the package's *distribution artifact*. The policy passes when every component checked is in order one way or the other. Reading the hashes of a reference or of an artifact needs AMPEL v1.5.1 or newer.

**Which components are checked** is set by two context values. `depth` says how many levels of dependencies below the software described are looked at: `1`, the default, stops at its direct dependencies, `0` checks the software alone and a negative value checks every component the SBOM lists. `includeFiles` adds the components that are files; by default only packages are checked.

The SBOM is read through [protobom](https://github.com/protobom/protobom), so SPDX and CycloneDX documents are handled alike.

## Overview

| Property | Value |
|----------|-------|
| **Type** | Policy |
| **ID** | `PROTOBOM-SBOM-HASH-ALGORITHMS` |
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
    P["🛡️ Component Hash Algorithms"]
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

**On pass:** The hashes of the components checked name their algorithm

**On fail:** Components of the SBOM carry no hash of a recognized algorithm
**Guidance:** Name the algorithm of each hash of the components listed in the `missing` output by its standard name: `SHA256`.

### Tenet: `artifact`

**Evaluation:**
```cel
size(outputs.missing) > 0 && outputs.missing.all(l, size(l) == 0)
```

**Outputs:**
- `missing`: `size(sboms) > 0 ? sboms[0].get_node_list().get_root_nodes().map(r, (int(conte...`

**On pass:** The hashes of the distribution artifacts of the components checked name their algorithm

**On fail:** Components of the SBOM have no distribution artifact with a hash of a recognized algorithm
**Guidance:** In SPDX 3, tie each package listed in the `missing` output to the file it is delivered as by a `hasDistributionArtifact` relationship, and give that file a hash in `verifiedUsing` with its `algorithm`.

