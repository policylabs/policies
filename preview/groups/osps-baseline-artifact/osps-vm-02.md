# Vulnerability Reporting Contacts

The project MUST publish contacts and process for reporting vulnerabilities.

Checked through the project's Security Insights data with the `security-insights/vulnerability-reporting-contact` policy.

This is the group for an artifact. Its evidence is about the commit the artifact was built from, so the group first gets from the artifact to that commit: through the artifact's [SLSA build provenance](https://slsa.dev/spec/v1.2/build-provenance), which names the commit among what the build resolved. When the artifact has no build provenance, it reads the commit from its SBOM instead, as the reference to the revision of the component the SBOM describes. The SBOM is read through protobom, so one in SPDX 2, SPDX 3 or CycloneDX is followed alike.

## Overview

| Property | Value |
|----------|-------|
| **Type** | PolicyGroup |
| **ID** | `OSPS-VM-02` |
| **Blocks** | 1 |
| **Enforce** | ON |

## Structure

```mermaid
flowchart TD
    G["📂 OSPS-VM-02"]
    G --> G_B0["⚡ Block 1"]
    G_B0 --> G_B0_P0["🛡️ Vulnerability Reporting Contact"]
```

## Block: `block-1` (assert: AND)

### Vulnerability Reporting Contact

Checks that the project **names who to report a vulnerability to**, by reading the project's attested [Security Insights](https://github.com/ossf/security-insights) file.

The policy passes when the file has a contact for vulnerability reports, in `project.vulnerability-reporting.contact`. Whether the project accepts reports is checked by `SI-VULN-REPORTING`.

The field is in the `project` section of the file. The file of a repository that takes its project data from another file (`project-si-source`) has no such section, and fails.

#### Overview

| Property | Value |
|----------|-------|
| **Type** | Policy |
| **ID** | `SI-VULN-REP-CONTACT` |
| **Assert mode** | AND |
| **Tenets** | 1 |
| **Enforce** | ON |

#### Tenets

##### Tenet: `01-si`

**Attestation types:**
- `https://github.com/ossf/security-insights-spec`

**Evaluation:**
```cel
outputs.contact != null 
```

**Outputs:**
- `contact`: `has(predicates[0].data.project) ? ('vulnerability-reporting' in predicates[0]...`

**On pass:** The Security Insights file has a contact for vulnerability reports.

**On fail:** The Security Insights file has no contact for vulnerability reports.
**Guidance:** Name who receives vulnerability reports in the Security Insights file, under project.vulnerability-reporting.contact.


