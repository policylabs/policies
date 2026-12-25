# Code Review Required

Checks that **changes require review by a second person**, by reading the repository's [SLSA source provenance](https://slsa.dev/spec/v1.2/source-requirements#two-party-review).

The policy passes when the provenance of the commit lists the control `SLSA_SOURCE_SCS_TWO_PARTY_REVIEW`, the name the SLSA source tool gives it, or `REVIEW_ENFORCED`, the name it wrote before.

It fails when the provenance lists neither, and when there is no source provenance of the commit.

## Overview

| Property | Value |
|----------|-------|
| **Type** | Policy |
| **ID** | `SLSA-SRC-REVIEW` |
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
    P["🛡️ Code Review Required"]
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
outputs.controls.exists(c, c == 'SLSA_SOURCE_SCS_TWO_PARTY_REVIEW' || c == 'REVIEW_ENFORCED')
```

**Outputs:**
- `controls`: `has(predicates[0].data.controls) ? predicates[0].data.controls.map(c, c.name)...`

**On pass:** Repository enforces code review

**On fail:** The source provenance does not record that changes require review

