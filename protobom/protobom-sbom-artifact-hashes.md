# Deployable Component Hashes

Checks that the SBOM records a **hash of the deployable form** of the software it describes and of its dependencies: a checksum of the file a component is delivered as, by which the file can be checked against the SBOM.

**Fails** when any of them records no such hash, or when the SBOM describes no software. The components at fault are listed in the `missing` output of each tenet.

The context value `algorithm` names the hash algorithm that has to be there, as protobom names it (`SHA256`, `SHA512`). Left empty, the default, any hash will do. BSI TR-03183 asks for `SHA512`.

**Two shapes are accepted**, as the formats differ in where they keep what is known about the file a component is delivered as. In CycloneDX it is recorded on the component itself. In SPDX 3 the file is an element of its own, tied to the package as its *distribution artifact* (`hasDistributionArtifact`). The policy passes when every component checked is in order one way or the other. On a CycloneDX component the hash is one of the component's own or one of an external reference of it, where the BSI guideline puts it (the `distribution` reference). In SPDX 3 it is a hash of the distribution artifact.

**Which components are checked** is set by two context values. `depth` says how many levels of dependencies below the software described are looked at: `1`, the default, stops at its direct dependencies, `0` checks the software alone and a negative value checks every component the SBOM lists. `includeFiles` adds the components that are files; by default only packages are checked.

The SBOM is read through [protobom](https://github.com/protobom/protobom). Reading the hashes of a reference needs AMPEL v1.5.1 or newer.

## Overview

| Property | Value |
|----------|-------|
| **Type** | Policy |
| **ID** | `PROTOBOM-ARTIFACT-HASHES` |
| **Assert mode** | OR |
| **Tenets** | 2 |
| **Enforce** | ON |

## Context Values

| Name | Type | Required | Default |
|------|------|----------|---------|
| `algorithm` | string | no | `` |
| `depth` | int | no | `1` |
| `includeFiles` | bool | no | `false` |

## Structure

```mermaid
flowchart TD
    subgraph inputs["Inputs"]
        A0["📄 https://cyclonedx.org/bom"]
        A1["📄 https://spdx.dev/Document"]
        A2["📄 https://spdx.dev/Document/v3"]
        C0["⚙️ algorithm: string = #quot;#quot;"]
        C1["⚙️ depth: int = 1"]
        C2["⚙️ includeFiles: bool = false"]
    end
    P["🛡️ Deployable Component Hashes"]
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

**On pass:** The components checked record a hash of their deployable form

**On fail:** Components of the SBOM record no hash of their deployable form, or none of the algorithm asked for
**Guidance:** In CycloneDX, give each component listed in the `missing` output the hash of the file it is delivered as: in the `hashes` of its `distribution` external reference, or in its own.

### Tenet: `artifact`

**Evaluation:**
```cel
size(outputs.missing) > 0 && outputs.missing.all(l, size(l) == 0)
```

**Outputs:**
- `missing`: `size(sboms) > 0 ? sboms[0].get_node_list().get_root_nodes().map(r, (int(conte...`

**On pass:** The components checked have a distribution artifact with a hash

**On fail:** Components of the SBOM have no distribution artifact with a hash, or none of the algorithm asked for
**Guidance:** In SPDX 3, tie each package listed in the `missing` output to the file it is delivered as by a `hasDistributionArtifact` relationship, and give that file a hash in `verifiedUsing`.

