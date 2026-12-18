# Security Assessments Listed

Checks that the project **lists its security assessments**, by reading the project's attested [Security Insights](https://github.com/ossf/security-insights) file.

The policy passes when the file has security assessments under `repository.security.assessments`: the project's own (`self`) or those of third parties (`third-party`). What the assessments say, and how old they are, is not read.

## Overview

| Property | Value |
|----------|-------|
| **Type** | Policy |
| **ID** | `SI-ASSESSMENTS` |
| **Assert mode** | AND |
| **Tenets** | 1 |
| **Enforce** | ON |

## Structure

```mermaid
flowchart TD
    subgraph inputs["Inputs"]
        A0["📄 https://github.com/ossf/security-insights-spec"]
    end
    P["🛡️ Security Assessments Listed"]
    inputs --> P
    P --> P_T0["📋 01-si<br/>github.com/ossf/security-insights-spec"]
```

## Tenets

### Tenet: `01-si`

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

