# User Guides Published

The project documentation MUST provide user guides for all basic functionality.

The group takes either of two documents, and one is enough:

- the project's SBOM points to its documentation, with the `sbom-has-reference` policy: an external reference of type `DOCUMENTATION` on the component the SBOM describes, or
- its Security Insights file links to the detailed guide of the project, with the `security-insights/has-documentation` policy.

Neither follows the link, so what the documentation covers is not checked.

This is the group for an artifact. Its evidence is about the commit the artifact was built from, so the group first gets from the artifact to that commit: through the artifact's [SLSA build provenance](https://slsa.dev/spec/v1.2/build-provenance), which names the commit among what the build resolved. When the artifact has no build provenance, it reads the commit from its SBOM instead, as the reference to the revision of the component the SBOM describes. The SBOM is read through protobom, so one in SPDX 2, SPDX 3 or CycloneDX is followed alike.

## Overview

| Property | Value |
|----------|-------|
| **Type** | PolicyGroup |
| **ID** | `OSPS-DO-01` |
| **Blocks** | 1 |
| **Enforce** | ON |

## Structure

```mermaid
flowchart TD
    G["📂 OSPS-DO-01"]
    G --> G_B0{"⚡ Block 1<br/>ANY policy passing suffices"}
    G_B0 --> G_B0_P0["🛡️ Project Reference in SBOM"]
    G_B0 --> G_B0_P1["🛡️ Documentation Linked"]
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
| **ID** | `sbom-has-documentation` |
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

### Documentation Linked

Checks that the project **links to its documentation**, by reading the project's attested [Security Insights](https://github.com/ossf/security-insights) file.

The policy passes when the file links to the detailed guide of the project, in `project.documentation.detailed-guide`. The document the link points to is not read.

The field is in the `project` section of the file. The file of a repository that takes its project data from another file (`project-si-source`) has no such section, and fails.

#### Overview

| Property | Value |
|----------|-------|
| **Type** | Policy |
| **ID** | `SI-HAS-DOCUMENTATION` |
| **Assert mode** | AND |
| **Tenets** | 2 |
| **Enforce** | ON |

#### Tenets

##### Tenet: `00`

**Attestation types:**
- `https://github.com/ossf/security-insights-spec`

**Evaluation:**
```cel
size(predicates) > 0
```

**On pass:** Found an attested Security Insights file.

**On fail:** No attested Security Insights file was found.
**Guidance:** Add a Security Insights file to the repository and publish it in an attestation.

##### Tenet: `01`

**Attestation types:**
- `https://github.com/ossf/security-insights-spec`

**Evaluation:**
```cel
outputs["docs"] != ""
```

**Outputs:**
- `docs`: `has(predicates[0].data.project) && "documentation" in predicates[0].data.proj...`

**On pass:** The Security Insights file links to the project's detailed guide.

**On fail:** The Security Insights file does not link to the project's detailed guide.
**Guidance:** Link to the documentation of the project from the Security Insights file, under project.documentation.detailed-guide.


