# Dependency Policy Linked

Checks that the project **publishes how it manages its dependencies**, by reading the project's attested [Security Insights](https://github.com/ossf/security-insights) file.

The policy passes when the file links to the dependency management policy of the repository, in `repository.documentation.dependency-management-policy`. The document the link points to is not read.

## Overview

| Property | Value |
|----------|-------|
| **Type** | Policy |
| **ID** | `SI-DEPENDENCY-POLICY` |
| **Assert mode** | AND |
| **Tenets** | 1 |
| **Enforce** | ON |

## Structure

```mermaid
flowchart TD
    subgraph inputs["Inputs"]
        A0["📄 https://github.com/ossf/security-insights-spec"]
    end
    P["🛡️ Dependency Policy Linked"]
    inputs --> P
    P --> P_T0["📋 01-si<br/>github.com/ossf/security-insights-spec"]
```

## Tenets

### Tenet: `01-si`

**Attestation types:**
- `https://github.com/ossf/security-insights-spec`

**Evaluation:**
```cel
outputs.deppolicy != '' 
```

**Outputs:**
- `deppolicy`: `has(predicates[0].data.repository) ? (has(predicates[0].data.repository.docum...`

**On pass:** The Security Insights file links to the dependency management policy.

**On fail:** The Security Insights file does not link to a dependency management policy.
**Guidance:** Write down how the project chooses, updates and checks its dependencies, and link to the document from the Security Insights file, under repository.documentation.dependency-management-policy.

