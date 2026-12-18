# Signature Verification Instructions

Checks that the project **tells its users how to verify its signatures**, by reading the project's attested [Security Insights](https://github.com/ossf/security-insights) file.

The policy passes when the file links to the instructions to verify the signatures of the project's releases, in `project.documentation.signature-verification`. The document the link points to is not read.

The field is in the `project` section of the file. The file of a repository that takes its project data from another file (`project-si-source`) has no such section, and fails.

## Overview

| Property | Value |
|----------|-------|
| **Type** | Policy |
| **ID** | `SI-SIGNATURE-VERIFY` |
| **Assert mode** | AND |
| **Tenets** | 1 |
| **Enforce** | ON |

## Structure

```mermaid
flowchart TD
    subgraph inputs["Inputs"]
        A0["📄 https://github.com/ossf/security-insights-spec"]
    end
    P["🛡️ Signature Verification Instructions"]
    inputs --> P
    P --> P_T0["📋 01-si<br/>github.com/ossf/security-insights-spec"]
```

## Tenets

### Tenet: `01-si`

**Attestation types:**
- `https://github.com/ossf/security-insights-spec`

**Evaluation:**
```cel
outputs['verify'] != '' 
```

**Outputs:**
- `verify`: `has(predicates[0].data.project) ? (has(predicates[0].data.project.documentati...`

**On pass:** The Security Insights file links to the instructions to verify signatures.

**On fail:** The Security Insights file does not link to instructions to verify signatures.
**Guidance:** Write down how to verify the signatures of the project's releases and link to the document from the Security Insights file, under project.documentation.signature-verification.

