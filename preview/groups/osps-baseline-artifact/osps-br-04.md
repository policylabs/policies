# Change Log With Release

All releases MUST provide a descriptive log of functional and security modifications.

The group takes any of three things, and one is enough:

- the project's SBOM points to its release notes, with the `sbom-has-reference` policy: an external reference of type `RELEASE_NOTES` or `RELEASE_HISTORY` on the component the SBOM describes,
- the SBOM lists a changelog among the files of the repository, with the `sbom/sbom-contains-changelog` policy, or
- the project's Security Insights file says where the changelog is, with the `security-insights/changelog` policy.

None of them reads the log, so what it describes is not checked.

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
    G --> G_B0{"⚡ Block 1<br/>ANY policy passing suffices"}
    G_B0 --> G_B0_P0["🛡️ Project Reference in SBOM"]
    G_B0 --> G_B0_P1["🛡️ Changelog in SBOM"]
    G_B0 --> G_B0_P2["🛡️ Changelog Linked"]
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
| **ID** | `sbom-has-release-notes` |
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

### Changelog Linked

Reads the project's attested [Security Insights](https://github.com/ossf/security-insights-spec) file. Fails when the release changelog field is not set.

#### Overview

| Property | Value |
|----------|-------|
| **Type** | Policy |
| **ID** | `SI-CHANGELOG` |
| **Assert mode** | AND |
| **Tenets** | 1 |
| **Enforce** | ON |

#### Tenets

##### Tenet: `01-si`

**Attestation types:**
- `https://github.com/ossf/security-insights-spec`

**Evaluation:**
```cel
outputs.changelog != '' 
```

**Outputs:**
- `changelog`: `has(predicates[0].data.repository) ? (has(predicates[0].data.repository.relea...`

**On pass:** Found a changelog entry in the project's security insights file.

**On fail:** Could not detect a changelog file in the security insights file.
**Guidance:** Add a changelog entry to your SI file under repository.release.changelog


