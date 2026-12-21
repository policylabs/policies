# User Guides Published

The project documentation MUST provide user guides for all basic functionality.

Checked through the project's Security Insights data with the `security-insights/has-documentation` policy.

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
    G --> G_B0["⚡ Block 1"]
    G_B0 --> G_B0_P0["🛡️ Documentation Linked"]
```

## Block: `block-1` (assert: AND)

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


