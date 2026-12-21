# Security Requirements on All Codebases

Any additional subproject code repositories produced by the project and compiled into a release MUST enforce the same security requirements as the primary repository.

Checked through the project's Security Insights data with the `security-insights/has-subprojects` policy.

This is the group for an artifact. Its evidence is about the commit the artifact was built from, so the group first gets from the artifact to that commit: through the artifact's [SLSA build provenance](https://slsa.dev/spec/v1.2/build-provenance), which names the commit among what the build resolved. When the artifact has no build provenance, it reads the commit from its SBOM instead, as the reference to the revision of the component the SBOM describes. The SBOM is read through protobom, so one in SPDX 2, SPDX 3 or CycloneDX is followed alike.

## Overview

| Property | Value |
|----------|-------|
| **Type** | PolicyGroup |
| **ID** | `OSPS-QA-04` |
| **Blocks** | 1 |
| **Enforce** | ON |

## Structure

```mermaid
flowchart TD
    G["📂 OSPS-QA-04"]
    G --> G_B0["⚡ Block 1"]
    G_B0 --> G_B0_P0["🛡️ Subprojects Declared"]
```

## Block: `block-1` (assert: AND)

### Subprojects Declared

Checks that the project **lists its repositories**, by reading the project's attested [Security Insights](https://github.com/ossf/security-insights) file.

The policy passes when the file has the list of the repositories of the project, in `project.repositories`. The list itself is not read: one with no entries passes.

The field is in the `project` section of the file. The file of a repository that takes its project data from another file (`project-si-source`) has no such section, and fails.

#### Overview

| Property | Value |
|----------|-------|
| **Type** | Policy |
| **ID** | `SI-HAS-SUBPROJECTS` |
| **Assert mode** | AND |
| **Tenets** | 1 |
| **Enforce** | ON |

#### Tenets

##### Tenet: `01-si`

**Attestation types:**
- `https://github.com/ossf/security-insights-spec`

**Evaluation:**
```cel
outputs.subprojects.found
```

**Outputs:**
- `subprojects`: `has(predicates[0].data.project) ? (has(predicates[0].data.project.repositorie...`

**On pass:** The Security Insights file lists the repositories of the project.

**On fail:** The Security Insights file does not list the repositories of the project.
**Guidance:** List the repositories of the project, this one and its subprojects, in the Security Insights file under project.repositories.


