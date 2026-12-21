# License in a Well Known Location

All licenses for the project's source code MUST be maintained in a standard location within the project's repository.

Checked through the release SBOM with the `sbom/sbom-contains-license-file` policy, which looks for a license file among the project's files.

This is the group for an artifact. Its evidence is about the commit the artifact was built from, so the group first gets from the artifact to that commit: through the artifact's [SLSA build provenance](https://slsa.dev/spec/v1.2/build-provenance), which names the commit among what the build resolved. When the artifact has no build provenance, it reads the commit from its SBOM instead, as the reference to the revision of the component the SBOM describes. The SBOM is read through protobom, so one in SPDX 2, SPDX 3 or CycloneDX is followed alike.

## Overview

| Property | Value |
|----------|-------|
| **Type** | PolicyGroup |
| **ID** | `OSPS-LE-03` |
| **Blocks** | 1 |
| **Enforce** | ON |

## Structure

```mermaid
flowchart TD
    G["📂 OSPS-LE-03"]
    G --> G_B0["⚡ Block 1"]
    G_B0 --> G_B0_P0["🛡️ License File in SBOM"]
```

## Block: `block-1` (assert: AND)

### License File in SBOM

Checks that the project has its **license** in its repository, by looking for it among the files listed in its SBOM.

A file counts when it is at the top of the repository and is named:

- `LICENSE` or `LICENCE`
- `COPYING`
- `UNLICENSE`

alone or followed by a dot or a dash and anything else, as in `LICENSE.md`, `LICENSE-MIT` or `COPYING.LESSER`. Any file in a `LICENSE/` or `LICENSES/` directory at the top of the repository counts too. Upper and lower case are not told apart.

A license file in another directory does not count: it is most often that of a dependency kept with the code.

The policy fails when the SBOM lists no such file, also when the SBOM does not list the files of the project at all: it needs an SBOM of the source code, with its files. It does not read the file: which license it is, is not checked.

#### Overview

| Property | Value |
|----------|-------|
| **Type** | Policy |
| **ID** | `sbom-contains-license-file` |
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

**On pass:** Found a license file in the project's SBOM.

**On fail:** Could not find a license file among the files in the SBOM.
**Guidance:** Add the text of the project's license in a file named LICENSE at the top of the repository. If the file is there, check that the SBOM lists the project's files.


