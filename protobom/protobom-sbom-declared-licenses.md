# Declared Component Licenses

Checks that the SBOM states the **declared licences** of the software it describes and of its dependencies: the licences the creator of the component released it under, whatever it is handed on with. BSI TR-03183 calls them the *original licences*.

**Fails** when any of them states none, or when the SBOM describes no software. The components at fault are listed in the `missing` output. A licence of `NOASSERTION` or `NONE` is none.

The declared licences are not always known, and guidelines such as BSI TR-03183 ask for them only where they exist: a set would usually make this check advisory.

**Which components are checked** is set by two context values. `depth` says how many levels of dependencies below the software described are looked at: `1`, the default, stops at its direct dependencies, `0` checks the software alone and a negative value checks every component the SBOM lists. `includeFiles` adds the components that are files; by default only packages are checked.

The SBOM is read through [protobom](https://github.com/protobom/protobom). They are the licences a package is tied to by `hasDeclaredLicense` in SPDX 3, the declared licence of an SPDX 2 package, and the licences of a CycloneDX component that are not acknowledged as concluded.

## Overview

| Property | Value |
|----------|-------|
| **Type** | Policy |
| **ID** | `PROTOBOM-DECLARED-LICENSES` |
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
    P["🛡️ Declared Component Licenses"]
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

**On pass:** The components checked state the licence

**On fail:** Components of the SBOM do not state the licence
**Guidance:** Record the licence of each component listed in the `missing` output as an SPDX licence identifier or expression. They are the licences a package is tied to by `hasDeclaredLicense` in SPDX 3, the declared licence of an SPDX 2 package, and the licences of a CycloneDX component that are not acknowledged as concluded.

