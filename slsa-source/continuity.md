# Continuity Enforced

Checks that **branch protection has been enforced continuously**, by reading the repository's [SLSA source provenance](https://slsa.dev/spec/v1.2/source-requirements#continuity).

The policy passes when the provenance of the commit lists the control `SLSA_SOURCE_SCS_CONTINUITY`, the name the SLSA source tool gives it, or `CONTINUITY_ENFORCED`, the name it wrote before.

It fails when the provenance lists neither, and when there is no source provenance of the commit.

## Overview

| Property | Value |
|----------|-------|
| **Type** | Policy |
| **ID** | `SLSA-SRC-CONTINUITY` |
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
    P["🛡️ Continuity Enforced"]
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
outputs.controls.exists(c, c == 'SLSA_SOURCE_SCS_CONTINUITY' || c == 'CONTINUITY_ENFORCED')
```

**Outputs:**
- `controls`: `has(predicates[0].data.controls) ? predicates[0].data.controls.map(c, c.name)...`

**On pass:** Repository has continous enforcement of branch protection

**On fail:** The source provenance does not record continuous enforcement of branch protection

