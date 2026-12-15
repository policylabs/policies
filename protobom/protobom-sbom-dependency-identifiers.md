# Dependency Identifiers

Checks that the dependencies of the software the SBOM describes carry **software identifiers**, such as package URLs (purl) or CPEs.

An identifier may not exist for every component, so not all of them need one: at least one identified dependency is taken as the sign that whoever made the SBOM looked up what could be looked up.

**Fails** when the software has dependencies within the depth checked and none of them carries an identifier, or when the SBOM describes no software. Software with no dependencies passes. The dependencies with no identifier are listed in the `missing` output.

**Which components are checked** is set by two context values. `depth` says how many levels of dependencies below the software described are looked at: `1`, the default, stops at its direct dependencies, `0` checks nothing and a negative value checks every component the SBOM lists. `includeFiles` adds the components that are files; by default only packages are checked.

The identifiers of the software itself are checked by `PROTOBOM-IDENTIFIERS`.

The SBOM is read through [protobom](https://github.com/protobom/protobom), so SPDX and CycloneDX documents are handled alike.

## Overview

| Property | Value |
|----------|-------|
| **Type** | Policy |
| **ID** | `PROTOBOM-DEPENDENCY-IDENTIFIERS` |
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
    P["🛡️ Dependency Identifiers"]
    inputs --> P
    P --> P_T0["📋 tenet-1"]
```

## Tenets

### Tenet: `tenet-1`

**Evaluation:**
```cel
size(outputs.counts) > 0 && outputs.counts.all(c, c[0] == 0 || c[1] > 0)
```

**Outputs:**
- `counts`: `size(sboms) > 0 ? sboms[0].get_node_list().get_root_nodes().map(r, [size((int...`
- `missing`: `size(sboms) > 0 ? sboms[0].get_node_list().get_root_nodes().map(r, (int(conte...`

**On pass:** Direct dependencies of the software described carry software identifiers

**On fail:** None of the direct dependencies of the software described carries a software identifier
**Guidance:** Record the identifiers of the dependencies that have one, such as a package URL (purl) or a CPE: an external reference (`externalRefs`) of an SPDX package, or the `purl` or `cpe` of a CycloneDX component. Most SBOM generators add them when they know the package ecosystem.

