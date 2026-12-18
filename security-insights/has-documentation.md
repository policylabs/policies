# Documentation Linked

Checks that the project **links to its documentation**, by reading the project's attested [Security Insights](https://github.com/ossf/security-insights) file.

The policy passes when the file links to the detailed guide of the project, in `project.documentation.detailed-guide`. The document the link points to is not read.

The field is in the `project` section of the file. The file of a repository that takes its project data from another file (`project-si-source`) has no such section, and fails.

## Overview

| Property | Value |
|----------|-------|
| **Type** | Policy |
| **ID** | `SI-HAS-DOCUMENTATION` |
| **Assert mode** | AND |
| **Tenets** | 2 |
| **Enforce** | ON |

## Structure

```mermaid
flowchart TD
    subgraph inputs["Inputs"]
        A0["📄 https://github.com/ossf/security-insights-spec"]
    end
    P["🛡️ Documentation Linked"]
    inputs --> P
    P --> P_M{"ALL tenets must pass"}
    P_M --> P_T0["📋 00<br/>github.com/ossf/security-insights-spec"]
    P_M --> P_T1["📋 01<br/>github.com/ossf/security-insights-spec"]
```

## Tenets

### Tenet: `00`

**Attestation types:**
- `https://github.com/ossf/security-insights-spec`

**Evaluation:**
```cel
size(predicates) > 0
```

**On pass:** Found an attested Security Insights file.

**On fail:** No attested Security Insights file was found.
**Guidance:** Add a Security Insights file to the repository and publish it in an attestation.

### Tenet: `01`

**Attestation types:**
- `https://github.com/ossf/security-insights-spec`

**Evaluation:**
```cel
outputs["docs"] != ""
```

**Outputs:**
- `docs`: `has(predicates[0].data.project) && "documentation" in predicates[0].data.proj...`

**On pass:** The Security Insights file links to the project's detailed guide.

**On fail:** The Security Insights file does not link to the project's detailed guide.
**Guidance:** Link to the documentation of the project from the Security Insights file, under project.documentation.detailed-guide.

