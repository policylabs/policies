# Source Code Publicly Readable

The project's source code and change history MUST be publicly readable and have a static URL.

Checked through the attested repository data with the `snappy/repo-public-git` policy.

The evidence is about the repository, not the commit. The group gets from the commit to it through the repository named in the commit's [SLSA source provenance](https://github.com/slsa-framework/source-tool). When the commit has no source provenance, it reads the repository from its SBOM instead, in the same way.

This is the group for an artifact. Its evidence is about the commit the artifact was built from, so the group first gets from the artifact to that commit: through the artifact's [SLSA build provenance](https://slsa.dev/spec/v1.2/build-provenance), which names the commit among what the build resolved. When the artifact has no build provenance, it reads the commit from its SBOM instead, as the reference to the revision of the component the SBOM describes. The SBOM is read through protobom, so one in SPDX 2, SPDX 3 or CycloneDX is followed alike.

## Overview

| Property | Value |
|----------|-------|
| **Type** | PolicyGroup |
| **ID** | `OSPS-QA-01` |
| **Blocks** | 1 |
| **Enforce** | ON |

## Structure

```mermaid
flowchart TD
    G["📂 OSPS-QA-01"]
    G --> G_B0["⚡ Block 1"]
    G_B0 --> G_B0_P0["🛡️ Public Git Repository"]
```

## Block: `block-1` (assert: AND)

### Public Git Repository

Checks that the **code of the project is in a public git repository**, by reading the settings of the repository attested in a [snappy](https://github.com/carabiner-dev/snappy) snapshot.

The policy passes when:

- the visibility of the repository is `public`, and
- the repository has a git URL to read it from.

It fails when the repository is private or internal.

#### Overview

| Property | Value |
|----------|-------|
| **Type** | Policy |
| **ID** | `SNAPPY-REPO-PUBLIC-GIT` |
| **Assert mode** | AND |
| **Tenets** | 2 |
| **Enforce** | ON |

#### Tenets

##### Tenet: `01`

**Attestation types:**
- `http://github.com/carabiner-dev/snappy/specs/github/repo.yaml`
- `http://github.com/carabiner-dev/snappy/specs/repo.yaml`

**Evaluation:**
```cel
outputs["public"]
```

**Outputs:**
- `public`: `has(predicates[0].data.values.visibility) ? predicates[0].data.values.visibil...`

**On pass:** The repository is public.

**On fail:** The repository is not public.
**Guidance:** Change the visibility of the repository to public in its settings.

##### Tenet: `02`

**Attestation types:**
- `http://github.com/carabiner-dev/snappy/specs/github/repo.yaml`
- `http://github.com/carabiner-dev/snappy/specs/repo.yaml`

**Evaluation:**
```cel
outputs["git"] != ''
```

**Outputs:**
- `git`: `has(predicates[0].data.values.git_url) ? predicates[0].data.values.git_url : '' `

**On pass:** The code is in a git repository.

**On fail:** The snapshot of the repository has no git URL.
**Guidance:** Keep the code of the project in a git repository. If it is, take the snapshot again with a snappy spec that keeps git_url.


