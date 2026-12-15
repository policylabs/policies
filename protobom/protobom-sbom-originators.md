# Component Creators

Checks that the SBOM names the **creator** of the software it describes and of its dependencies: the entity that created the component and, where it still does, maintains it. The creator is not the supplier, which is whoever hands the component on.

**Fails** when any of them names no creator, or when the SBOM describes no software. The components at fault are listed in the `missing` output.

With the context value `requireContact` set, a name is not enough: a creator has to carry an **email address or a URL**, its own or that of one of its contacts, as guidelines such as BSI TR-03183 ask.

**Which components are checked** is set by two context values. `depth` says how many levels of dependencies below the software described are looked at: `1`, the default, stops at its direct dependencies, `0` checks the software alone and a negative value checks every component the SBOM lists. `includeFiles` adds the components that are files; by default only packages are checked.

The SBOM is read through [protobom](https://github.com/protobom/protobom), so SPDX and CycloneDX documents are handled alike: the creator is the originator of an SPDX package and the manufacturer or the authors of a CycloneDX component. Reading the manufacturer needs AMPEL v1.5.1 or newer.

## Overview

| Property | Value |
|----------|-------|
| **Type** | Policy |
| **ID** | `PROTOBOM-ORIGINATORS` |
| **Assert mode** | AND |
| **Tenets** | 1 |
| **Enforce** | ON |

## Context Values

| Name | Type | Required | Default |
|------|------|----------|---------|
| `depth` | int | no | `1` |
| `includeFiles` | bool | no | `false` |
| `requireContact` | bool | no | `false` |

## Structure

```mermaid
flowchart TD
    subgraph inputs["Inputs"]
        A0["📄 https://cyclonedx.org/bom"]
        A1["📄 https://spdx.dev/Document"]
        A2["📄 https://spdx.dev/Document/v3"]
        C0["⚙️ depth: int = 1"]
        C1["⚙️ includeFiles: bool = false"]
        C2["⚙️ requireContact: bool = false"]
    end
    P["🛡️ Component Creators"]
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

**On pass:** The components checked name their creator

**On fail:** Components of the SBOM name no creator, or none that can be reached
**Guidance:** Record the creator of each component listed in the `missing` output: the originator of an SPDX package (`originatedBy`, `PackageOriginator`), or the `manufacturer` of a CycloneDX component. Where a contact is required, give the creator an email address or a URL: an external identifier of the SPDX agent, or the `url` or a contact's `email` of the CycloneDX manufacturer.

