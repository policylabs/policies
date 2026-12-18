# Security Assessment Maintained

The project MUST assess the security posture of all software assets in the project.

Checked through the project's Security Insights data with the `security-insights/assessments` policy.

## Overview

| Property | Value |
|----------|-------|
| **Type** | PolicyGroup |
| **ID** | `OSPS-SA-03` |
| **Blocks** | 1 |
| **Enforce** | ON |

## Structure

```mermaid
flowchart TD
    G["📂 OSPS-SA-03"]
    G --> G_B0["⚡ Block 1"]
    G_B0 --> G_B0_P0["🛡️ Security Assessments Listed"]
```

## Block: `block-1` (assert: AND)

### Security Assessments Listed

Checks that the project **lists its security assessments**, by reading the project's attested [Security Insights](https://github.com/ossf/security-insights) file.

The policy passes when the file has security assessments under `repository.security.assessments`: the project's own (`self`) or those of third parties (`third-party`). What the assessments say, and how old they are, is not read.

#### Overview

| Property | Value |
|----------|-------|
| **Type** | Policy |
| **ID** | `SI-ASSESSMENTS` |
| **Assert mode** | AND |
| **Tenets** | 1 |
| **Enforce** | ON |

#### Tenets

##### Tenet: `01-si`

**Attestation types:**
- `https://github.com/ossf/security-insights-spec`

**Evaluation:**
```cel
size(outputs.assessments) > 0
```

**Outputs:**
- `assessments`: `has(predicates[0].data.repository) && has(predicates[0].data.repository.secur...`

**On pass:** The Security Insights file lists a security assessment.

**On fail:** The Security Insights file lists no security assessment.
**Guidance:** Assess the security of the project and record the assessment in the Security Insights file, under repository.security.assessments.


