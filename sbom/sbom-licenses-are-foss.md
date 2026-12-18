# Open Source Licenses

Checks that **every license in the SBOM** is an open source license: those of the project and those of each of its dependencies and files.

The policy reads the licenses of all the components the SBOM lists and fails when:

- one of them is not an approved license, or
- no component in the SBOM has a license.

A component with no license is passed over: the policy checks the licenses there are, not that each component has one.

The licenses approved are those the [OSI](https://opensource.org/licenses) or the [FSF](https://www.gnu.org/licenses/license-list.html) approve, by their [SPDX identifier](https://spdx.org/licenses/). A license written any other way, or an expression of several (`MIT OR Apache-2.0`), is not recognized.

To check the license of the project alone, and not those of what it depends on, use `sbom-project-licenses-are-foss`.

## Overview

| Property | Value |
|----------|-------|
| **Type** | Policy |
| **ID** | `sbom-licenses-are-foss` |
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
    P["🛡️ Open Source Licenses"]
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
size(outputs.licenses) > 0 && outputs.licenses.all(license, license in outputs.license_list)
```

**Outputs:**
- `license_list`: `['0BSD', 'AAL', 'AFL-1.1', 'AFL-1.2', 'AFL-2.0', 'AFL-2.1', 'AFL-3.0', 'AGPL-...`
- `licenses`: `sboms[0].get_node_list().get_nodes().map(n, n.licenses).flatten()`

**On pass:** Every license in the SBOM is an approved open source license.

**On fail:** The SBOM has no licenses, or has licenses that are not approved open source licenses.
**Guidance:** Generate the SBOM with a tool that records the license of each component. If a dependency has a license that the OSI or the FSF do not approve, replace it.

