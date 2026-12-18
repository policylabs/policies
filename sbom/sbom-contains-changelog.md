# Changelog in SBOM

Checks that the project keeps a **changelog** in its repository, by looking for it among the files listed in its SBOM.

A file counts when it has one of these names, alone or with a `.md`, `.rst`, `.txt` or `.adoc` extension:

- `CHANGELOG`
- `CHANGES`
- `HISTORY`
- `NEWS`
- `RELEASE_NOTES`, `RELEASE-NOTES` or `RELEASENOTES`

and is at the top of the repository or in `docs/`. Upper and lower case are not told apart. A file of that name anywhere else, such as in the code of a dependency, does not count, and neither does a package of that name.

The policy fails when the SBOM lists no such file, also when the SBOM does not list the files of the project at all: it needs an SBOM of the source code, with its files. It does not read the file: what the changelog says of a release is not checked.

## Overview

| Property | Value |
|----------|-------|
| **Type** | Policy |
| **ID** | `sbom-contains-changelog` |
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
    P["🛡️ Changelog in SBOM"]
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

**On pass:** Found a changelog in the project's SBOM.

**On fail:** Could not find a changelog among the files in the SBOM.
**Guidance:** Keep a log of the changes of each release in a CHANGELOG.md file at the top of the repository or in docs/. If the file is there, check that the SBOM lists the project's files.

