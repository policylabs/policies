# Open Source Project License

Checks that **the project is under an open source license**, by reading the licenses of the top-level components of its SBOM: what the SBOM describes.

The policy fails when:

- a top-level component has no license,
- one of its licenses is not an approved license, or
- the SBOM has no top-level component.

The licenses of the dependencies are not read.

The licenses approved are those the [OSI](https://opensource.org/licenses) or the [FSF](https://www.gnu.org/licenses/license-list.html) approve, by their [SPDX identifier](https://spdx.org/licenses/). A license written any other way, or an expression of several (`MIT OR Apache-2.0`), is not recognized.

To check the licenses of the dependencies too, use `sbom-licenses-are-foss`.

## Overview

| Property | Value |
|----------|-------|
| **Type** | Policy |
| **ID** | `sbom-project-licenses-are-foss` |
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
    P["🛡️ Open Source Project License"]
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
size(outputs.licenses) > 0 && outputs.licenses.all(l, size(l) > 0 && l.all(license, license in outputs.license_list))
```

**Outputs:**
- `license_list`: `['0BSD', 'AAL', 'AFL-1.1', 'AFL-1.2', 'AFL-2.0', 'AFL-2.1', 'AFL-3.0', 'AGPL-...`
- `licenses`: `sboms[0].get_node_list().get_root_nodes().map(n, n.licenses)`

**On pass:** The project is under an approved open source license.

**On fail:** The project has no license in its SBOM, or has one that is not an approved open source license.
**Guidance:** Generate the SBOM with a tool that records the license of the project in the component the SBOM describes, and release the project under a license that the OSI or the FSF approve.

