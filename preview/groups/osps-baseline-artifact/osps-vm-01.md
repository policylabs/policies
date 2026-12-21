# Coordinated Vulnerability Disclosure Policy

The project documentation MUST include a policy for coordinated vulnerability disclosure, with a clear timeframe for response.

Checked through the release SBOM with the `sbom/sbom-contains-security-md` policy, which looks for a `SECURITY.md` file.

This is the group for an artifact. Its evidence is about the commit the artifact was built from, so the group first gets from the artifact to that commit: through the artifact's [SLSA build provenance](https://slsa.dev/spec/v1.2/build-provenance), which names the commit among what the build resolved. When the artifact has no build provenance, it reads the commit from its SBOM instead, as the reference to the revision of the component the SBOM describes. The SBOM is read through protobom, so one in SPDX 2, SPDX 3 or CycloneDX is followed alike.

## Overview

| Property | Value |
|----------|-------|
| **Type** | PolicyGroup |
| **ID** | `OSPS-VM-01` |
| **Blocks** | 1 |
| **Enforce** | ON |

## Structure

```mermaid
flowchart TD
    G["📂 OSPS-VM-01"]
    G --> G_B0["⚡ Block 1"]
    G_B0 --> G_B0_P0["🛡️ Security Policy in SBOM"]
```

## Block: `block-1` (assert: AND)

### Security Policy in SBOM

Checks that the project has a **security policy** in its repository, by looking for it among the files listed in its SBOM.

A file counts when it is named `SECURITY`, alone or with a `.md`, `.rst`, `.txt` or `.adoc` extension, and is in one of the places a security policy is looked for:

- the top of the repository
- `docs/`
- `.github/`

Upper and lower case are not told apart. A file of that name anywhere else, such as in the code of a dependency, does not count.

The policy fails when the SBOM lists no such file, also when the SBOM does not list the files of the project at all: it needs an SBOM of the source code, with its files.

#### Overview

| Property | Value |
|----------|-------|
| **Type** | Policy |
| **ID** | `sbom-contains-security-md` |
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

**On pass:** Found the project's security policy in its SBOM.

**On fail:** Could not find a security policy among the files in the SBOM.
**Guidance:** Write how to report a vulnerability to the project in a SECURITY.md file at the top of the repository, in docs/ or in .github/. If the file is there, check that the SBOM lists the project's files.


