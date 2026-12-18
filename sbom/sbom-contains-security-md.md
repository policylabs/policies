# Security Policy in SBOM

Checks that the project has a **security policy** in its repository, by looking for it among the files listed in its SBOM.

A file counts when it is named `SECURITY`, alone or with a `.md`, `.rst`, `.txt` or `.adoc` extension, and is in one of the places a security policy is looked for:

- the top of the repository
- `docs/`
- `.github/`

Upper and lower case are not told apart. A file of that name anywhere else, such as in the code of a dependency, does not count.

The policy fails when the SBOM lists no such file, also when the SBOM does not list the files of the project at all: it needs an SBOM of the source code, with its files.

## Overview

| Property | Value |
|----------|-------|
| **Type** | Policy |
| **ID** | `sbom-contains-security-md` |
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
    P["🛡️ Security Policy in SBOM"]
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

**On pass:** Found the project's security policy in its SBOM.

**On fail:** Could not find a security policy among the files in the SBOM.
**Guidance:** Write how to report a vulnerability to the project in a SECURITY.md file at the top of the repository, in docs/ or in .github/. If the file is there, check that the SBOM lists the project's files.

