# Use MFA for Sensitive Actions

The project's version control system MUST require multi-factor authentication for collaborators modifying the project repository settings or accessing sensitive data.

GitHub requires two-factor authentication of those who contribute code, so the control is met by a repository that is on GitHub. The group establishes that it is in one of two ways, and either is enough:

- the commit's [SLSA source provenance](https://github.com/slsa-framework/source-tool) is of a repository on GitHub, with the `slsa-source/ghorg` policy, or
- its SBOM, in SPDX or CycloneDX, names a repository on GitHub as the source of what it describes, with the `sbom-source-on-github` policy.

This is the group for an artifact. Its evidence is about the commit the artifact was built from, so the group first gets from the artifact to that commit: through the artifact's [SLSA build provenance](https://slsa.dev/spec/v1.2/build-provenance), which names the commit among what the build resolved. When the artifact has no build provenance, it reads the commit from its SBOM instead, as the reference to the revision of the component the SBOM describes. The SBOM is read through protobom, so one in SPDX 2, SPDX 3 or CycloneDX is followed alike.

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

Checks that **the code the SBOM describes is on GitHub**, by reading the reference to its repository in the SBOM.

The policy looks at the top-level components of the SBOM, the project or the artifact the SBOM is of, and passes when one has a reference to a version control repository on `github.com`: an external reference of the version control type, or one written for a version control tool, as `git+https://github.com/owner/repo`, with or without the revision after an `@`. The repositories found are listed in the `repositories` output.

The SBOM is read through [protobom](https://github.com/protobom/protobom), so SPDX 2, SPDX 3 and CycloneDX documents are handled alike. This is the next version of the policy: the one in the main tree reads SPDX 2 documents only.

It answers the same question as `slsa-source/ghorg` does from the SLSA source provenance, for a commit that has an SBOM and no source provenance.

It fails when the repository is on another host, when the SBOM names no repository and when there is no SBOM. The references of the dependencies are not read.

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


