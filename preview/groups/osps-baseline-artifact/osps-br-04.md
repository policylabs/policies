# Change Log With Release

All releases MUST provide a descriptive log of functional and security modifications.

Checked through the release SBOM with the `sbom/sbom-contains-changelog` policy, which looks for a changelog among the project's files.

This is the group for an artifact. Its evidence is about the commit the artifact was built from, so the group first gets from the artifact to that commit: through the artifact's [SLSA build provenance](https://slsa.dev/spec/v1.2/build-provenance), which names the commit among what the build resolved. When the artifact has no build provenance, it reads the commit from its SBOM instead, as the reference to the revision of the component the SBOM describes. The SBOM is read through protobom, so one in SPDX 2, SPDX 3 or CycloneDX is followed alike.

## Overview

| Property | Value |
|----------|-------|
| **Type** | PolicyGroup |
| **ID** | `OSPS-BR-04` |
| **Blocks** | 1 |
| **Enforce** | ON |

## Structure

```mermaid
flowchart TD
    G["📂 OSPS-BR-04"]
    G --> G_B0["⚡ Block 1"]
    G_B0 --> G_B0_P0["🛡️ Changelog in SBOM"]
```

## Block: `block-1` (assert: AND)

### Changelog in SBOM

Checks that the project keeps a **changelog** in its repository, by looking for it among the files listed in its SBOM.

A file counts when it has one of these names, alone or with a `.md`, `.rst`, `.txt` or `.adoc` extension:

- `CHANGELOG`
- `CHANGES`
- `HISTORY`
- `NEWS`
- `RELEASE_NOTES`, `RELEASE-NOTES` or `RELEASENOTES`

and is at the top of the repository or in `docs/`. Upper and lower case are not told apart. A file of that name anywhere else, such as in the code of a dependency, does not count, and neither does a package of that name.

The policy fails when the SBOM lists no such file, also when the SBOM does not list the files of the project at all: it needs an SBOM of the source code, with its files. It does not read the file: what the changelog says of a release is not checked.

#### Overview

| Property | Value |
|----------|-------|
| **Type** | Policy |
| **ID** | `sbom-contains-changelog` |
| **Assert mode** | AND |
| **Tenets** | 1 |
| **Enforce** | ON |

#### Tenets

##### Tenet: `01-sbom`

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


