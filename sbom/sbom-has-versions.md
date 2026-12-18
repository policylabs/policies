# Component Versions in SBOM

Checks that **what the SBOM describes has a version**: every top-level component of the SBOM, the project or the artifact the SBOM is of.

The policy fails when:

- a top-level component has no version, or
- the SBOM has no top-level component.

Any value counts as a version: a release number, a tag or the commit the SBOM was generated from. The versions of the dependencies are not read.

## Overview

| Property | Value |
|----------|-------|
| **Type** | Policy |
| **ID** | `sbom-has-versions` |
| **Assert mode** | AND |
| **Tenets** | 1 |
| **Enforce** | ON |

## Structure

```mermaid
flowchart TD
    subgraph inputs["Inputs"]
        A0["📄 https://cyclonedx.org/bom"]
        A1["📄 https://spdx.dev/Document"]
        A2["📄 https://spdx.dev/Document/v3"]
    end
    P["🛡️ Component Versions in SBOM"]
    inputs --> P
    P --> P_T0["📋 01-sbom<br/>spdx.dev/Document, spdx.dev/Document/v3, cyclonedx.org/bom"]
```

## Tenets

### Tenet: `01-sbom`

**Attestation types:**
- `https://spdx.dev/Document`
- `https://spdx.dev/Document/v3`
- `https://cyclonedx.org/bom`

**Evaluation:**
```cel
size(outputs.versions) > 0 && outputs.versions.all(s, s != "")
```

**Outputs:**
- `versions`: `sboms[0].get_node_list().get_root_nodes().map(s, s.version)`

**On pass:** Every top-level component of the SBOM has a version.

**On fail:** The SBOM has no top-level component, or one that has no version.
**Guidance:** Generate the SBOM with a tool that records the version of the project in the component the SBOM describes: its release, its tag or its commit.

