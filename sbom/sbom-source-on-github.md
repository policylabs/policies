# Source on GitHub

Checks that **the code the SBOM describes is on GitHub**, by reading the reference to its repository in an SPDX SBOM.

The policy looks at the package the SBOM describes and passes when it has an external reference to a git repository on `github.com`, written as `git+https://github.com/owner/repo`, with or without the revision after an `@`. It is what [unpack](https://github.com/carabiner-dev/unpack) writes when it extracts the SBOM of a repository.

It answers the same question as `slsa-source/ghorg` does from the SLSA source provenance, for a commit that has an SBOM and no source provenance.

It fails when the repository is on another host, when the SBOM names no repository and when there is no SPDX SBOM of the commit. The references of the dependencies are not read.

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
        A0["📄 https://spdx.dev/Document"]
    end
    P["🛡️ Source on GitHub"]
    inputs --> P
    P --> P_T0["📋 01<br/>spdx.dev/Document"]
```

## Tenets

### Tenet: `01`

**Attestation types:**
- `https://spdx.dev/Document`

**Evaluation:**
```cel
predicates.exists(p, has(p.data.packages) && has(p.data.relationships) && p.data.packages.filter(k, k.SPDXID in p.data.relationships.filter(r, r.relationshipType == 'DESCRIBES').map(r, r.relatedSpdxElement)).exists(k, has(k.externalRefs) && k.externalRefs.exists(e, e.referenceLocator.matches('^git\\+https://github\\.com/[^/@]+/[^/@]+'))))
```

**On pass:** The SBOM names a repository on GitHub as the source of what it describes.

**On fail:** The SBOM does not name a repository on GitHub as the source of what it describes.
**Guidance:** Generate the SPDX SBOM of the repository with a reference to it, as unpack does, and publish it in an attestation whose subject is the commit. The policies that rely on GitHub need the repository to be on github.com.

