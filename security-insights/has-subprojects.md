# Subprojects Declared

Checks that the project **lists its repositories**, by reading the project's attested [Security Insights](https://github.com/ossf/security-insights) file.

The policy passes when the file has the list of the repositories of the project, in `project.repositories`. The list itself is not read: one with no entries passes.

The field is in the `project` section of the file. The file of a repository that takes its project data from another file (`project-si-source`) has no such section, and fails.

## Overview

| Property | Value |
|----------|-------|
| **Type** | Policy |
| **ID** | `SI-HAS-SUBPROJECTS` |
| **Assert mode** | AND |
| **Tenets** | 1 |
| **Enforce** | ON |

## Structure

```mermaid
flowchart TD
    subgraph inputs["Inputs"]
        A0["📄 https://github.com/ossf/security-insights-spec"]
    end
    P["🛡️ Subprojects Declared"]
    inputs --> P
    P --> P_T0["📋 01-si<br/>github.com/ossf/security-insights-spec"]
```

## Tenets

### Tenet: `01-si`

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

