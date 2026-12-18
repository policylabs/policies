# Hosted on GitHub

Checks that **the repository is on GitHub**, by reading the repository's [SLSA source provenance](https://slsa.dev/spec/v1.2/source-requirements).

The policy takes the repository the provenance is about (`repoUri`) and passes when it is a repository on `github.com`. It is the first link of the policies that go from a commit to its repository and its organization: those that read GitHub settings build on it.

It fails for a repository on another host, and when there is no source provenance of the commit.

## Overview

| Property | Value |
|----------|-------|
| **Type** | Policy |
| **ID** | `SLSA-SRC-GHORG` |
| **Assert mode** | AND |
| **Tenets** | 1 |
| **Enforce** | ON |

## Structure

```mermaid
flowchart TD
    subgraph inputs["Inputs"]
        A0["📄 https://github.com/slsa-framework/slsa-source-poc/source-provenance/v1-draft"]
        A1["📄 https://github.com/slsa-framework/source-tool/source-provenance/v1"]
    end
    P["🛡️ Hosted on GitHub"]
    inputs --> P
    P --> P_T0["📋 01<br/>github.com/slsa-framework/source-tool/source-provenance/v1, github.com/slsa-framework/slsa-source-poc/source-provenance/v1-draft"]
```

## Tenets

### Tenet: `01`

**Attestation types:**
- `https://github.com/slsa-framework/source-tool/source-provenance/v1`
- `https://github.com/slsa-framework/slsa-source-poc/source-provenance/v1-draft`

**Evaluation:**
```cel
outputs.org.name.indexOf('github.com') == 0 
```

**Outputs:**
- `org`: `github.orgDescriptorFromURI(predicate.data.repoUri)`

**On pass:** The source provenance is of a repository on GitHub.

**On fail:** The source provenance is not of a repository on GitHub.
**Guidance:** The policies that read GitHub settings need the repository to be on github.com. Check the repository the SLSA source provenance was generated for.

