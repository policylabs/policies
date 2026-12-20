# Use MFA for Sensitive Actions

The project's version control system MUST require multi-factor authentication for collaborators modifying the project repository settings or accessing sensitive data.

GitHub requires two-factor authentication of those who contribute code, so the control is met by a repository that is on GitHub. The group establishes that it is in one of two ways, and either is enough:

- the commit's [SLSA source provenance](https://github.com/slsa-framework/source-tool) is of a repository on GitHub, with the `slsa-source/ghorg` policy, or
- its SPDX SBOM names a repository on GitHub as the source of what it describes, with the `sbom/sbom-source-on-github` policy.

This is the next version of the group: the one in the main tree reads the source provenance only.

## Overview

| Property | Value |
|----------|-------|
| **Type** | PolicyGroup |
| **ID** | `OSPS-AC-01` |
| **Blocks** | 1 |
| **Enforce** | ON |

## Structure

```mermaid
flowchart TD
    G["📂 OSPS-AC-01"]
    G --> G_B0{"⚡ Block 1<br/>ANY policy passing suffices"}
    G_B0 --> G_B0_P0["🛡️ Hosted on GitHub"]
    G_B0 --> G_B0_P1["🛡️ Source on GitHub"]
```

## Block: `block-1` (assert: OR)

### Hosted on GitHub

Checks that **the repository is on GitHub**, by reading the repository's [SLSA source provenance](https://slsa.dev/spec/v1.2/source-requirements).

The policy takes the repository the provenance is about (`repoUri`) and passes when it is a repository on `github.com`. It is the first link of the policies that go from a commit to its repository and its organization: those that read GitHub settings build on it.

It fails for a repository on another host, and when there is no source provenance of the commit.

#### Overview

| Property | Value |
|----------|-------|
| **Type** | Policy |
| **ID** | `SLSA-SRC-GHORG` |
| **Assert mode** | AND |
| **Tenets** | 1 |
| **Enforce** | ON |

#### Tenets

##### Tenet: `01`

**Attestation types:**
- `https://github.com/slsa-framework/source-tool/source-provenance/v1`
- `https://github.com/slsa-framework/slsa-source-poc/source-provenance/v1-draft`

**Evaluation:**
```cel
outputs.org.name.indexOf('github.com') == 0 
```

**Outputs:**
- `org`: `github.orgDescriptorFromURI(predicate.data.repoUri)`

**On pass:** The source provenance is of a repository on GitHub.

**On fail:** The source provenance is not of a repository on GitHub.
**Guidance:** The policies that read GitHub settings need the repository to be on github.com. Check the repository the SLSA source provenance was generated for.

### Source on GitHub

Checks that **the code the SBOM describes is on GitHub**, by reading the reference to its repository in an SPDX SBOM.

The policy looks at the package the SBOM describes and passes when it has an external reference to a git repository on `github.com`, written as `git+https://github.com/owner/repo`, with or without the revision after an `@`. It is what [unpack](https://github.com/carabiner-dev/unpack) writes when it extracts the SBOM of a repository.

It answers the same question as `slsa-source/ghorg` does from the SLSA source provenance, for a commit that has an SBOM and no source provenance.

It fails when the repository is on another host, when the SBOM names no repository and when there is no SPDX SBOM of the commit. The references of the dependencies are not read.

#### Overview

| Property | Value |
|----------|-------|
| **Type** | Policy |
| **ID** | `sbom-source-on-github` |
| **Assert mode** | AND |
| **Tenets** | 1 |
| **Enforce** | ON |

#### Tenets

##### Tenet: `01`

**Attestation types:**
- `https://spdx.dev/Document`

**Evaluation:**
```cel
predicates.exists(p, has(p.data.packages) && has(p.data.relationships) && p.data.packages.filter(k, k.SPDXID in p.data.relationships.filter(r, r.relationshipType == 'DESCRIBES').map(r, r.relatedSpdxElement)).exists(k, has(k.externalRefs) && k.externalRefs.exists(e, e.referenceLocator.matches('^git\\+https://github\\.com/[^/@]+/[^/@]+'))))
```

**On pass:** The SBOM names a repository on GitHub as the source of what it describes.

**On fail:** The SBOM does not name a repository on GitHub as the source of what it describes.
**Guidance:** Generate the SPDX SBOM of the repository with a reference to it, as unpack does, and publish it in an attestation whose subject is the commit. The policies that rely on GitHub need the repository to be on github.com.


