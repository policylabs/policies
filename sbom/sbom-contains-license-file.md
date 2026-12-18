# License File in SBOM

Checks that the project has its **license** in its repository, by looking for it among the files listed in its SBOM.

A file counts when it is at the top of the repository and is named:

- `LICENSE` or `LICENCE`
- `COPYING`
- `UNLICENSE`

alone or followed by a dot or a dash and anything else, as in `LICENSE.md`, `LICENSE-MIT` or `COPYING.LESSER`. Any file in a `LICENSE/` or `LICENSES/` directory at the top of the repository counts too. Upper and lower case are not told apart.

A license file in another directory does not count: it is most often that of a dependency kept with the code.

The policy fails when the SBOM lists no such file, also when the SBOM does not list the files of the project at all: it needs an SBOM of the source code, with its files. It does not read the file: which license it is, is not checked.

## Overview

| Property | Value |
|----------|-------|
| **Type** | Policy |
| **ID** | `sbom-contains-license-file` |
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
    P["🛡️ License File in SBOM"]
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
size(outputs["files"]) > 0
```

**Outputs:**
- `files`: `sboms[0].get_node_list().get_nodes().filter(n, string(n.type) == 'FILE' && n....`

**On pass:** Found a license file in the project's SBOM.

**On fail:** Could not find a license file among the files in the SBOM.
**Guidance:** Add the text of the project's license in a file named LICENSE at the top of the repository. If the file is there, check that the SBOM lists the project's files.

