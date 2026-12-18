# Dependency Management Policy

The project documentation MUST include a description of how the project selects, obtains, and tracks its dependencies.

Checked through the project's Security Insights data with the `security-insights/dependency-policy` policy.

## Overview

| Property | Value |
|----------|-------|
| **Type** | PolicyGroup |
| **ID** | `OSPS-DO-06` |
| **Blocks** | 1 |
| **Enforce** | ON |

## Structure

```mermaid
flowchart TD
    G["📂 OSPS-DO-06"]
    G --> G_B0["⚡ Block 1"]
    G_B0 --> G_B0_P0["🛡️ Dependency Policy Linked"]
```

## Block: `block-1` (assert: AND)

### Dependency Policy Linked

Checks that the project **publishes how it manages its dependencies**, by reading the project's attested [Security Insights](https://github.com/ossf/security-insights) file.

The policy passes when the file links to the dependency management policy of the repository, in `repository.documentation.dependency-management-policy`. The document the link points to is not read.

#### Overview

| Property | Value |
|----------|-------|
| **Type** | Policy |
| **ID** | `SI-DEPENDENCY-POLICY` |
| **Assert mode** | AND |
| **Tenets** | 1 |
| **Enforce** | ON |

#### Tenets

##### Tenet: `01-si`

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


