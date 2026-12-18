# Issues Enabled

Checks that the **repository takes issues**, by reading the settings of the repository attested in a [snappy](https://github.com/carabiner-dev/snappy) snapshot.

The policy passes when the issues feature of the repository is enabled (`has_issues`), and fails when it is off or when there is no snapshot of the repository.

## Overview

| Property | Value |
|----------|-------|
| **Type** | Policy |
| **ID** | `SNAPPY-REPO-HAS-ISSUES` |
| **Assert mode** | AND |
| **Tenets** | 2 |
| **Enforce** | ON |

## Structure

```mermaid
flowchart TD
    subgraph inputs["Inputs"]
        A0["📄 http://github.com/carabiner-dev/snappy/specs/github/repo.yaml"]
        A1["📄 http://github.com/carabiner-dev/snappy/specs/repo.yaml"]
    end
    P["🛡️ Issues Enabled"]
    inputs --> P
    P --> P_M{"ALL tenets must pass"}
    P_M --> P_T0["📋 00<br/>github.com/carabiner-dev/snappy/specs/github/repo.yaml, github.com/carabiner-dev/snappy/specs/repo.yaml"]
    P_M --> P_T1["📋 01<br/>github.com/carabiner-dev/snappy/specs/github/repo.yaml, github.com/carabiner-dev/snappy/specs/repo.yaml"]
```

## Tenets

### Tenet: `00`

**Attestation types:**
- `http://github.com/carabiner-dev/snappy/specs/github/repo.yaml`
- `http://github.com/carabiner-dev/snappy/specs/repo.yaml`

**Evaluation:**
```cel
size(predicates) > 0
```

**On pass:** Found an attested snapshot of the repository.

**On fail:** No attested snapshot of the repository was found.
**Guidance:** Take a snapshot of the repository with snappy (the github/repo spec) and publish it in an attestation.

### Tenet: `01`

**Attestation types:**
- `http://github.com/carabiner-dev/snappy/specs/github/repo.yaml`
- `http://github.com/carabiner-dev/snappy/specs/repo.yaml`

**Evaluation:**
```cel
outputs["issues"]
```

**Outputs:**
- `issues`: `has(predicates[0].data.values.has_issues) ? predicates[0].data.values.has_iss...`

**On pass:** Issues are enabled in the repository.

**On fail:** Issues are not enabled in the repository.
**Guidance:** Turn on Issues in the settings of the repository, under Features.

