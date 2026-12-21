# Source on GitHub

Checks that **the code the SBOM describes is on GitHub**, by reading the reference to its repository in the SBOM.

The policy looks at the top-level components of the SBOM, the project or the artifact the SBOM is of, and passes when one has a reference to a version control repository on `github.com`: an external reference of the version control type, or one written for a version control tool, as `git+https://github.com/owner/repo`, with or without the revision after an `@`. The repositories found are listed in the `repositories` output.

The SBOM is read through [protobom](https://github.com/protobom/protobom), so SPDX 2, SPDX 3 and CycloneDX documents are handled alike. This is the next version of the policy: the one in the main tree reads SPDX 2 documents only.

It answers the same question as `slsa-source/ghorg` does from the SLSA source provenance, for a commit that has an SBOM and no source provenance.

It fails when the repository is on another host, when the SBOM names no repository and when there is no SBOM. The references of the dependencies are not read.

## Overview

| Property | Value |
|----------|-------|
| **Type** | Policy |
| **ID** | `sbom-source-on-github` |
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
    P["🛡️ Source on GitHub"]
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
outputs.repositories.exists(u, u.matches('^(git[+])?(https|ssh)://(git@)?github[.]com/[^/@]+/[^/@]+'))
```

**Outputs:**
- `repositories`: `size(sboms) > 0 ? sboms[0].get_node_list().get_root_nodes().map(n, n.external...`

**On pass:** The SBOM names a repository on GitHub as the source of what it describes.

**On fail:** The SBOM does not name a repository on GitHub as the source of what it describes.
**Guidance:** Generate the SBOM of the repository with a reference to it, as unpack does, and publish it in an attestation whose subject is the commit. The policies that rely on GitHub need the repository to be on github.com.

