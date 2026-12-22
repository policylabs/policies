# Coordinated Vulnerability Disclosure Policy

The project documentation MUST include a policy for coordinated vulnerability disclosure, with a clear timeframe for response.

The group reads the project's SBOM in either of two ways, and one is enough:

- the SBOM points to the security policy, with the `sbom-has-reference` policy: an external reference of type `SECURITY_POLICY` on the component the SBOM describes, or
- the SBOM lists the security policy among the files of the repository, with the `sbom/sbom-contains-security-md` policy, which looks for a `SECURITY.md` file.

Neither reads the policy, so the timeframe for response is not checked.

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
    G --> G_B0{"⚡ Block 1<br/>ANY policy passing suffices"}
    G_B0 --> G_B0_P0["🛡️ Project Reference in SBOM"]
    G_B0 --> G_B0_P1["🛡️ Security Policy in SBOM"]
```

## Block: `block-1` (assert: OR)

### Project Reference in SBOM

Checks that **the SBOM points to a resource of the project**: an external reference of a given type, as its issue tracker, its security policy or its release notes.

SBOM formats let a component say where the things around it are, each reference with a type. The policy reads the top-level components of the SBOM, the project or the artifact the SBOM is of, and passes when one of them has a reference of a type it was asked for, with a URL. The references found are listed in the `found` output.

**Which types** is the context value `reference_types`: one or more, separated by commas or spaces, and any of them is enough. They are the names [protobom](https://github.com/protobom/protobom) gives the types of both formats, such as `ISSUE_TRACKER`, `SECURITY_POLICY`, `SECURITY_CONTACT`, `RELEASE_NOTES`, `MAILING_LIST`, `CHAT`, `SUPPORT`, `DOCUMENTATION` or `SECURITY_THREAT_MODEL`. Case does not matter, and a dash is taken as an underscore, so CycloneDX's `issue-tracker` works as written. The value is required: there is no type the policy looks for by default.

**Formats.** CycloneDX and SPDX 3 have these types. SPDX 2 does not, beyond its security advisories: an SPDX 2 SBOM seldom has what the policy looks for.

**What it shows.** That the project points somewhere, not what is there: the URL is not fetched. The references of the dependencies are not read.

It fails when no top-level component has a reference of the types asked for, and when there is no SBOM.

#### Overview

| Property | Value |
|----------|-------|
| **Type** | Policy |
| **ID** | `sbom-has-security-policy` |
| **Assert mode** | AND |
| **Tenets** | 1 |
| **Enforce** | ON |

#### Context Values

| Name | Type | Required | Default |
|------|------|----------|---------|
| `reference_types` |  | no |  |

#### Tenets

##### Tenet: `01`

**Attestation types:**
- `https://spdx.dev/Document`
- `https://spdx.dev/Document/v3`
- `https://cyclonedx.org/bom`

**Evaluation:**
```cel
size(outputs.types) > 0 && size(outputs.found) > 0
```

**Outputs:**
- `found`: `size(sboms) > 0 ? sboms[0].get_node_list().get_root_nodes().map(n, n.external...`
- `types`: `context.reference_types.upperAscii().replace('-', '_').replace(',', ' ').spli...`

**On pass:** The SBOM has a reference of the type asked for in the component it describes.

**On fail:** The SBOM has no reference of the type asked for in the component it describes.
**Guidance:** Generate the SBOM with an external reference of that type on the component it describes, in CycloneDX or SPDX 3: its issue tracker, its security policy or whichever resource the check is for.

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


