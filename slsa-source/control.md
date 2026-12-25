# Source Control Enforced

Checks that the repository's [SLSA source provenance](https://slsa.dev/spec/v1.2/source-requirements#source-provenance) **lists a control**: the one named by the context value `control`.

The SLSA source tool writes in the provenance of a commit each control of the Source track it found enforced when the commit landed, by name (`SLSA_SOURCE_SCS_CONTINUITY`). This policy is the same check for any of them: a policy set references it once for each control it asks for and names the control there.

A control the tool wrote under another name before can be given as `alias` (`CONTINUITY_ENFORCED`), and either name passes.

**Fails** when the provenance lists neither name, and when there is no source provenance of the commit.

## Overview

| Property | Value |
|----------|-------|
| **Type** | Policy |
| **ID** | `SLSA-SRC-CONTROL` |
| **Assert mode** | AND |
| **Tenets** | 1 |
| **Enforce** | ON |

## Context Values

| Name | Type | Required | Default |
|------|------|----------|---------|
| `alias` | string | no | `` |
| `control` | string | **yes** |  |

## Structure

```mermaid
flowchart TD
    subgraph inputs["Inputs"]
        A0["📄 https://github.com/slsa-framework/slsa-source-poc/source-provenance/v1-draft"]
        A1["📄 https://github.com/slsa-framework/source-tool/source-provenance/v1"]
        C0["⚙️ alias: string = #quot;#quot;"]
        C1["⚙️ control: string (required)"]
    end
    P["🛡️ Source Control Enforced"]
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
outputs.controls.exists(c, c == context.control || (context.alias != '' && c == context.alias))
```

**Outputs:**
- `controls`: `has(predicates[0].data.controls) ? predicates[0].data.controls.map(c, c.name)...`

**On pass:** The source provenance lists the control

**On fail:** The source provenance does not list the control
**Guidance:** Enable the control in the repository and let the SLSA source tool attest the next commit

