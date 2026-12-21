# Roles and Responsibilities Published

The project documentation MUST include the roles and responsibilities for members of the project.

Checked through the project's Security Insights data with the `security-insights/roles` policy, which requires the project administrators to be listed.

This is the group for an artifact. Its evidence is about the commit the artifact was built from, so the group first gets from the artifact to that commit: through the artifact's [SLSA build provenance](https://slsa.dev/spec/v1.2/build-provenance), which names the commit among what the build resolved. When the artifact has no build provenance, it reads the commit from its SBOM instead, as the reference to the revision of the component the SBOM describes. The SBOM is read through protobom, so one in SPDX 2, SPDX 3 or CycloneDX is followed alike.

## Overview

| Property | Value |
|----------|-------|
| **Type** | PolicyGroup |
| **ID** | `OSPS-GV-01` |
| **Blocks** | 1 |
| **Enforce** | ON |

## Structure

```mermaid
flowchart TD
    G["📂 OSPS-GV-01"]
    G --> G_B0["⚡ Block 1"]
    G_B0 --> G_B0_P0["🛡️ Administrators Listed"]
```

## Block: `block-1` (assert: AND)

### Administrators Listed

Checks that the project **names its administrators**, by reading the project's attested [Security Insights](https://github.com/ossf/security-insights) file.

The policy passes when the file lists at least one administrator of the project, in `project.administrators`. Who they are is not read.

The field is in the `project` section of the file. The file of a repository that takes its project data from another file (`project-si-source`) has no such section, and fails.

#### Overview

| Property | Value |
|----------|-------|
| **Type** | Policy |
| **ID** | `SI-ROLES` |
| **Assert mode** | AND |
| **Tenets** | 1 |
| **Enforce** | ON |

#### Tenets

##### Tenet: `01-si`

**Attestation types:**
- `https://github.com/ossf/security-insights-spec`

**Evaluation:**
```cel
outputs.admins.found && size(outputs.admins.admins) > 0
```

**Outputs:**
- `admins`: `has(predicates[0].data.project) ? (has(predicates[0].data.project.administrat...`

**On pass:** The Security Insights file lists the administrators of the project.

**On fail:** The Security Insights file lists no administrators of the project.
**Guidance:** List the people who administer the project in the Security Insights file, under project.administrators.


