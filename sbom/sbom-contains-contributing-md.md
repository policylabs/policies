# Contributing Guide in SBOM

Checks that the project has a **contributing guide** in its repository, by looking for it among the files listed in its SBOM.

A file counts when it is named `CONTRIBUTING`, alone or with a `.md`, `.rst`, `.txt` or `.adoc` extension, and is in one of the places a contributing guide is looked for:

- the top of the repository
- `docs/`
- `.github/`

Upper and lower case are not told apart. A file of that name anywhere else, such as in the code of a dependency, does not count.

The policy fails when the SBOM lists no such file, also when the SBOM does not list the files of the project at all: it needs an SBOM of the source code, with its files.

## Overview

| Property | Value |
|----------|-------|
| **Type** | Policy |
| **ID** | `sbom-contains-contributing-md` |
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
    P["🛡️ Contributing Guide in SBOM"]
    inputs --> P
    P --> P_T0["📋 01<br/>spdx.dev/Document, spdx.dev/Document/v3, cyclonedx.org/bom"]
```

## Tenets

### Tenet: `01`

**Attestation types:**
- `https://spdx.dev/Document`
- `https://spdx.dev/Document/v3`
- `https://cyclonedx.org/bom`

**Evaluation:**
```cel
size(outputs['files']) > 0
```

**Outputs:**
- `files`: `sboms[0].get_node_list().get_nodes().filter(n, string(n.type) == 'FILE' && n....`

**On pass:** Found the project's contributing guide in its SBOM.

**On fail:** Could not find a contributing guide among the files in the SBOM.
**Guidance:** Write up how to contribute to the project in a CONTRIBUTING.md file at the top of the repository, in docs/ or in .github/. If the file is there, check that the SBOM lists the project's files.

