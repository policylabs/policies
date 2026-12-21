# Defect Reporting Mechanism

The project documentation MUST include a guide for reporting defects.

Checked through the project's Security Insights data with the `security-insights/vulnerability-reporting` policy.

This is the group for an artifact. Its evidence is about the commit the artifact was built from, so the group first gets from the artifact to that commit: through the artifact's [SLSA build provenance](https://slsa.dev/spec/v1.2/build-provenance), which names the commit among what the build resolved. When the artifact has no build provenance, it reads the commit from its SBOM instead, as the reference to the revision of the component the SBOM describes. The SBOM is read through protobom, so one in SPDX 2, SPDX 3 or CycloneDX is followed alike.

## Overview

| Property | Value |
|----------|-------|
| **Type** | PolicyGroup |
| **ID** | `OSPS-DO-02` |
| **Blocks** | 1 |
| **Enforce** | ON |

## Structure

```mermaid
flowchart TD
    G["📂 OSPS-DO-02"]
    G --> G_B0["⚡ Block 1"]
    G_B0 --> G_B0_P0["🛡️ Vulnerability Reports Accepted"]
```

## Block: `block-1` (assert: AND)

### Vulnerability Reports Accepted

Checks that the project **accepts vulnerability reports and names who to send them to**, by reading the project's attested [Security Insights](https://github.com/ossf/security-insights) file.

The policy passes when, under `project.vulnerability-reporting`:

- `reports-accepted` is true, and
- there is a `contact` to send the reports to.

The contact itself is not read.

The field is in the `project` section of the file. The file of a repository that takes its project data from another file (`project-si-source`) has no such section, and fails.

#### Overview

| Property | Value |
|----------|-------|
| **Type** | Policy |
| **ID** | `SI-VULN-REPORTING` |
| **Assert mode** | AND |
| **Tenets** | 2 |
| **Enforce** | ON |

#### Tenets

##### Tenet: `01`

**Attestation types:**
- `https://github.com/ossf/security-insights-spec`

**Evaluation:**
```cel
outputs["reporting"]  
```

**Outputs:**
- `reporting`: `has(predicates[0].data.project) && "vulnerability-reporting" in predicates[0]...`

**On pass:** The Security Insights file says the project accepts vulnerability reports.

**On fail:** The Security Insights file does not say the project accepts vulnerability reports.
**Guidance:** Set reports-accepted to true in the Security Insights file, under project.vulnerability-reporting.

##### Tenet: `02`

**Attestation types:**
- `https://github.com/ossf/security-insights-spec`

**Evaluation:**
```cel
outputs["vulnerability-report-contact"]  
```

**Outputs:**
- `vulnerability-report-contact`: `has(predicates[0].data.project) && "vulnerability-reporting" in predicates[0]...`

**On pass:** The Security Insights file has a contact for vulnerability reports.

**On fail:** The Security Insights file has no contact for vulnerability reports.
**Guidance:** Name who receives vulnerability reports in the Security Insights file, under project.vulnerability-reporting.contact.


