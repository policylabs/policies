# Organization Data Available

Checks that **attested data about the GitHub organization of the project is available**: a [snappy](https://github.com/carabiner-dev/snappy) snapshot of the organization's settings.

The policy only looks for the attestation and reads nothing in it. It is the first link of the policies that go from a repository to its organization, and those that read the settings of the organization build on it.

## Overview

| Property | Value |
|----------|-------|
| **Type** | Policy |
| **ID** | `SNAPPY-ORG-EXISTS` |
| **Assert mode** | AND |
| **Tenets** | 1 |
| **Enforce** | ON |

## Structure

```mermaid
flowchart TD
    subgraph inputs["Inputs"]
        A0["📄 http://github.com/carabiner-dev/snappy/specs/github/org.yaml"]
        A1["📄 http://github.com/carabiner-dev/snappy/specs/org.yaml"]
    end
    P["🛡️ Organization Data Available"]
    inputs --> P
    P --> P_T0["📋 01<br/>github.com/carabiner-dev/snappy/specs/github/org.yaml, github.com/carabiner-dev/snappy/specs/org.yaml"]
```

## Tenets

### Tenet: `01`

**Attestation types:**
- `http://github.com/carabiner-dev/snappy/specs/github/org.yaml`
- `http://github.com/carabiner-dev/snappy/specs/org.yaml`

**Evaluation:**
```cel
size(predicates) > 0
```

**On pass:** Found an attested snapshot of the GitHub organization.

**On fail:** No attested snapshot of the GitHub organization was found.
**Guidance:** Take a snapshot of the organization with snappy (the github/org spec) and publish it in an attestation.

