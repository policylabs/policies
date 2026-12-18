# Public Git Repository

Checks that the **code of the project is in a public git repository**, by reading the settings of the repository attested in a [snappy](https://github.com/carabiner-dev/snappy) snapshot.

The policy passes when:

- the visibility of the repository is `public`, and
- the repository has a git URL to read it from.

It fails when the repository is private or internal.

## Overview

| Property | Value |
|----------|-------|
| **Type** | Policy |
| **ID** | `SNAPPY-REPO-PUBLIC-GIT` |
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
    P["🛡️ Public Git Repository"]
    inputs --> P
    P --> P_M{"ALL tenets must pass"}
    P_M --> P_T0["📋 01<br/>github.com/carabiner-dev/snappy/specs/github/repo.yaml, github.com/carabiner-dev/snappy/specs/repo.yaml"]
    P_M --> P_T1["📋 02<br/>github.com/carabiner-dev/snappy/specs/github/repo.yaml, github.com/carabiner-dev/snappy/specs/repo.yaml"]
```

## Tenets

### Tenet: `01`

**Attestation types:**
- `http://github.com/carabiner-dev/snappy/specs/github/repo.yaml`
- `http://github.com/carabiner-dev/snappy/specs/repo.yaml`

**Evaluation:**
```cel
outputs["public"]
```

**Outputs:**
- `public`: `has(predicates[0].data.values.visibility) ? predicates[0].data.values.visibil...`

**On pass:** The repository is public.

**On fail:** The repository is not public.
**Guidance:** Change the visibility of the repository to public in its settings.

### Tenet: `02`

**Attestation types:**
- `http://github.com/carabiner-dev/snappy/specs/github/repo.yaml`
- `http://github.com/carabiner-dev/snappy/specs/repo.yaml`

**Evaluation:**
```cel
outputs["git"] != ''
```

**Outputs:**
- `git`: `has(predicates[0].data.values.git_url) ? predicates[0].data.values.git_url : '' `

**On pass:** The code is in a git repository.

**On fail:** The snapshot of the repository has no git URL.
**Guidance:** Keep the code of the project in a git repository. If it is, take the snapshot again with a snappy spec that keeps git_url.

