# Administrators Listed

Checks that the project **names its administrators**, by reading the project's attested [Security Insights](https://github.com/ossf/security-insights) file.

The policy passes when the file lists at least one administrator of the project, in `project.administrators`. Who they are is not read.

The field is in the `project` section of the file. The file of a repository that takes its project data from another file (`project-si-source`) has no such section, and fails.

## Overview

| Property | Value |
|----------|-------|
| **Type** | Policy |
| **ID** | `SI-ROLES` |
| **Assert mode** | AND |
| **Tenets** | 1 |
| **Enforce** | ON |

## Structure

```mermaid
flowchart TD
    subgraph inputs["Inputs"]
        A0["📄 https://github.com/ossf/security-insights-spec"]
    end
    P["🛡️ Administrators Listed"]
    inputs --> P
    P --> P_T0["📋 01-si<br/>github.com/ossf/security-insights-spec"]
```

## Tenets

### Tenet: `01-si`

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

