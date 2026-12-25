# SLSA Source Level 4

Checks a commit against the requirements of **[SLSA Source Level 4](https://slsa.dev/spec/v1.2/source-requirements): Two-party review**, by reading the source provenance the [SLSA source tool](https://github.com/slsa-framework/source-tool) attests for it.

The tool lists in the provenance each control of the Source track it found enforced when the commit landed. The set asks for the 14 controls the level requires, one policy each: every one references the same policy, which looks for one control, and names its control. Each is mapped to the control it answers, framework `SLSA`, class `SOURCE`, so its result reads as the control's identifier in the tool and in the Carabiner platform's framework (`SLSA_SOURCE_SCS_CONTINUITY`).

This is the next version of the set: it reads its policy from the tree it is in, where the one in the main tree embeds it as it was at a commit.

The set **fails** when a control of the level is missing from the provenance, and when the commit has no source provenance. It trusts what the provenance says: who signed it is for the verifier to pin.

## Overview

| Property | Value |
|----------|-------|
| **Type** | PolicySet |
| **ID** | `slsa-source-4` |
| **Enforce** | ON |
| **Policies** | 14 |

## Structure

```mermaid
flowchart TD
    S["📦 slsa-source-4"]
    S --> P0["🛡️ Source control system chosen"]
    P0 --> P0_T0["📋 01<br/>github.com/slsa-framework/source-tool/source-provenance/v1, github.com/slsa-framework/slsa-source-poc/source-provenance/v1-draft"]
    S --> P1["🛡️ Repositories uniquely identifiable"]
    P1 --> P1_T0["📋 01<br/>github.com/slsa-framework/source-tool/source-provenance/v1, github.com/slsa-framework/slsa-source-poc/source-provenance/v1-draft"]
    S --> P2["🛡️ Revisions immutable and identifiable"]
    P2 --> P2_T0["📋 01<br/>github.com/slsa-framework/source-tool/source-provenance/v1, github.com/slsa-framework/slsa-source-poc/source-provenance/v1-draft"]
    S --> P3["🛡️ Human readable changes"]
    P3 --> P3_T0["📋 01<br/>github.com/slsa-framework/source-tool/source-provenance/v1, github.com/slsa-framework/slsa-source-poc/source-provenance/v1-draft"]
    S --> P4["🛡️ Source verification summary attestations"]
    P4 --> P4_T0["📋 01<br/>github.com/slsa-framework/source-tool/source-provenance/v1, github.com/slsa-framework/slsa-source-poc/source-provenance/v1-draft"]
    S --> P5["🛡️ Access controlled and history enforced"]
    P5 --> P5_T0["📋 01<br/>github.com/slsa-framework/source-tool/source-provenance/v1, github.com/slsa-framework/slsa-source-poc/source-provenance/v1-draft"]
    S --> P6["🛡️ Safe expunging process"]
    P6 --> P6_T0["📋 01<br/>github.com/slsa-framework/source-tool/source-provenance/v1, github.com/slsa-framework/slsa-source-poc/source-provenance/v1-draft"]
    S --> P7["🛡️ History"]
    P7 --> P7_T0["📋 01<br/>github.com/slsa-framework/source-tool/source-provenance/v1, github.com/slsa-framework/slsa-source-poc/source-provenance/v1-draft"]
    S --> P8["🛡️ Continuity"]
    P8 --> P8_T0["📋 01<br/>github.com/slsa-framework/source-tool/source-provenance/v1, github.com/slsa-framework/slsa-source-poc/source-provenance/v1-draft"]
    S --> P9["🛡️ Identity management"]
    P9 --> P9_T0["📋 01<br/>github.com/slsa-framework/source-tool/source-provenance/v1, github.com/slsa-framework/slsa-source-poc/source-provenance/v1-draft"]
    S --> P10["🛡️ Source provenance"]
    P10 --> P10_T0["📋 01<br/>github.com/slsa-framework/source-tool/source-provenance/v1, github.com/slsa-framework/slsa-source-poc/source-provenance/v1-draft"]
    S --> P11["🛡️ Continuous technical controls"]
    P11 --> P11_T0["📋 01<br/>github.com/slsa-framework/source-tool/source-provenance/v1, github.com/slsa-framework/slsa-source-poc/source-provenance/v1-draft"]
    S --> P12["🛡️ Protected named references"]
    P12 --> P12_T0["📋 01<br/>github.com/slsa-framework/source-tool/source-provenance/v1, github.com/slsa-framework/slsa-source-poc/source-provenance/v1-draft"]
    S --> P13["🛡️ Two-party review"]
    P13 --> P13_T0["📋 01<br/>github.com/slsa-framework/source-tool/source-provenance/v1, github.com/slsa-framework/slsa-source-poc/source-provenance/v1-draft"]
```

## Policies

### Source control system chosen

Checks that the organization keeps the source in a **source control system** able to meet the level, a requirement from Source Level 1 on: [Source control system chosen](https://slsa.dev/spec/v1.2/source-requirements#choose-scs). It passes when the repository's source provenance lists the control `SLSA_SOURCE_ORG_SCS`.

#### Overview

| Property | Value |
|----------|-------|
| **Type** | Policy |
| **ID** | `slsa-source-org-scs` |
| **Assert mode** | AND |
| **Tenets** | 1 |
| **Enforce** | ON |

#### Context Values

| Name | Type | Required | Default |
|------|------|----------|---------|
| `alias` | string | no | `` |
| `control` |  | no |  |

#### Tenets

##### Tenet: `01`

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

### Repositories uniquely identifiable

Checks that the **repository is uniquely identifiable**, a requirement from Source Level 1 on: [Repositories uniquely identifiable](https://slsa.dev/spec/v1.2/source-requirements#repository-ids). It passes when the repository's source provenance lists the control `SLSA_SOURCE_SCS_REPO_ID`.

#### Overview

| Property | Value |
|----------|-------|
| **Type** | Policy |
| **ID** | `slsa-source-scs-repo-id` |
| **Assert mode** | AND |
| **Tenets** | 1 |
| **Enforce** | ON |

#### Context Values

| Name | Type | Required | Default |
|------|------|----------|---------|
| `alias` | string | no | `` |
| `control` |  | no |  |

#### Tenets

##### Tenet: `01`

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

### Revisions immutable and identifiable

Checks that **revisions are immutable and uniquely identifiable**, a requirement from Source Level 1 on: [Revisions immutable and identifiable](https://slsa.dev/spec/v1.2/source-requirements#revision-ids). It passes when the repository's source provenance lists the control `SLSA_SOURCE_SCS_REVISION_ID`.

#### Overview

| Property | Value |
|----------|-------|
| **Type** | Policy |
| **ID** | `slsa-source-scs-revision-id` |
| **Assert mode** | AND |
| **Tenets** | 1 |
| **Enforce** | ON |

#### Context Values

| Name | Type | Required | Default |
|------|------|----------|---------|
| `alias` | string | no | `` |
| `control` |  | no |  |

#### Tenets

##### Tenet: `01`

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

### Human readable changes

Checks that the source control system shows **changes in a form a person can read**, a requirement from Source Level 1 on: [Human readable changes](https://slsa.dev/spec/v1.2/source-requirements#human-readable-diff). It passes when the repository's source provenance lists the control `SLSA_SOURCE_SCS_DIFF_DISPLAY`.

#### Overview

| Property | Value |
|----------|-------|
| **Type** | Policy |
| **ID** | `slsa-source-scs-diff-display` |
| **Assert mode** | AND |
| **Tenets** | 1 |
| **Enforce** | ON |

#### Context Values

| Name | Type | Required | Default |
|------|------|----------|---------|
| `alias` | string | no | `` |
| `control` |  | no |  |

#### Tenets

##### Tenet: `01`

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

### Source verification summary attestations

Checks that a **source verification summary attestation** is issued for the revision, a requirement from Source Level 1 on: [Source verification summary attestations](https://slsa.dev/spec/v1.2/source-requirements#source-summary). It passes when the repository's source provenance lists the control `SLSA_SOURCE_SCS_VSA`.

#### Overview

| Property | Value |
|----------|-------|
| **Type** | Policy |
| **ID** | `slsa-source-scs-vsa` |
| **Assert mode** | AND |
| **Tenets** | 1 |
| **Enforce** | ON |

#### Context Values

| Name | Type | Required | Default |
|------|------|----------|---------|
| `alias` | string | no | `` |
| `control` |  | no |  |

#### Tenets

##### Tenet: `01`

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

### Access controlled and history enforced

Checks that the source control system is configured to **control access and enforce history**, a requirement from Source Level 2 on: [Access controlled and history enforced](https://slsa.dev/spec/v1.2/source-requirements#access-and-history). It passes when the repository's source provenance lists the control `SLSA_SOURCE_ORG_ACCESS_CONTROL`.

#### Overview

| Property | Value |
|----------|-------|
| **Type** | Policy |
| **ID** | `slsa-source-org-access-control` |
| **Assert mode** | AND |
| **Tenets** | 1 |
| **Enforce** | ON |

#### Context Values

| Name | Type | Required | Default |
|------|------|----------|---------|
| `alias` | string | no | `` |
| `control` |  | no |  |

#### Tenets

##### Tenet: `01`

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

### Safe expunging process

Checks that content leaves the repository only through a **safe expunging process**, a requirement from Source Level 2 on: [Safe expunging process](https://slsa.dev/spec/v1.2/source-requirements#safe-expunging-process). It passes when the repository's source provenance lists the control `SLSA_SOURCE_ORG_SAFE_EXPUNGE`.

#### Overview

| Property | Value |
|----------|-------|
| **Type** | Policy |
| **ID** | `slsa-source-org-safe-expunge` |
| **Assert mode** | AND |
| **Tenets** | 1 |
| **Enforce** | ON |

#### Context Values

| Name | Type | Required | Default |
|------|------|----------|---------|
| `alias` | string | no | `` |
| `control` |  | no |  |

#### Tenets

##### Tenet: `01`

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

### History

Checks that the **change history** of the branch is recorded and cannot be rewritten, a requirement from Source Level 2 on: [History](https://slsa.dev/spec/v1.2/source-requirements#history). It passes when the repository's source provenance lists the control `SLSA_SOURCE_SCS_HISTORY`.

#### Overview

| Property | Value |
|----------|-------|
| **Type** | Policy |
| **ID** | `slsa-source-scs-history` |
| **Assert mode** | AND |
| **Tenets** | 1 |
| **Enforce** | ON |

#### Context Values

| Name | Type | Required | Default |
|------|------|----------|---------|
| `alias` | string | no | `` |
| `control` |  | no |  |

#### Tenets

##### Tenet: `01`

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

### Continuity

Checks that the branch's controls have been **enforced continuously**, a requirement from Source Level 2 on: [Continuity](https://slsa.dev/spec/v1.2/source-requirements#continuity). It passes when the repository's source provenance lists the control `SLSA_SOURCE_SCS_CONTINUITY`.

#### Overview

| Property | Value |
|----------|-------|
| **Type** | Policy |
| **ID** | `slsa-source-scs-continuity` |
| **Assert mode** | AND |
| **Tenets** | 1 |
| **Enforce** | ON |

#### Context Values

| Name | Type | Required | Default |
|------|------|----------|---------|
| `alias` |  | no |  |
| `control` |  | no |  |

#### Tenets

##### Tenet: `01`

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

### Identity management

Checks that the source control system **identifies and authenticates** the actors, a requirement from Source Level 2 on: [Identity management](https://slsa.dev/spec/v1.2/source-requirements#identity-management). It passes when the repository's source provenance lists the control `SLSA_SOURCE_SCS_IDENTITY`.

#### Overview

| Property | Value |
|----------|-------|
| **Type** | Policy |
| **ID** | `slsa-source-scs-identity` |
| **Assert mode** | AND |
| **Tenets** | 1 |
| **Enforce** | ON |

#### Context Values

| Name | Type | Required | Default |
|------|------|----------|---------|
| `alias` | string | no | `` |
| `control` |  | no |  |

#### Tenets

##### Tenet: `01`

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

### Source provenance

Checks that **source provenance** is issued for the revisions of the branch, a requirement from Source Level 2 on: [Source provenance](https://slsa.dev/spec/v1.2/source-requirements#source-provenance). It passes when the repository's source provenance lists the control `SLSA_SOURCE_SCS_PROVENANCE`.

#### Overview

| Property | Value |
|----------|-------|
| **Type** | Policy |
| **ID** | `slsa-source-scs-provenance` |
| **Assert mode** | AND |
| **Tenets** | 1 |
| **Enforce** | ON |

#### Context Values

| Name | Type | Required | Default |
|------|------|----------|---------|
| `alias` |  | no |  |
| `control` |  | no |  |

#### Tenets

##### Tenet: `01`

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

### Continuous technical controls

Checks that the organization enforces what it claims through **continuous technical controls**, a requirement from Source Level 3 on: [Continuous technical controls](https://slsa.dev/spec/v1.2/source-requirements#technical-controls). It passes when the repository's source provenance lists the control `SLSA_SOURCE_ORG_CONTINUITY`.

#### Overview

| Property | Value |
|----------|-------|
| **Type** | Policy |
| **ID** | `slsa-source-org-continuity` |
| **Assert mode** | AND |
| **Tenets** | 1 |
| **Enforce** | ON |

#### Context Values

| Name | Type | Required | Default |
|------|------|----------|---------|
| `alias` | string | no | `` |
| `control` |  | no |  |

#### Tenets

##### Tenet: `01`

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

### Protected named references

Checks that **named references are protected** by technical controls, a requirement from Source Level 3 on: [Protected named references](https://slsa.dev/spec/v1.2/source-requirements#protected-refs). It passes when the repository's source provenance lists the control `SLSA_SOURCE_SCS_PROTECTED_REFS`.

#### Overview

| Property | Value |
|----------|-------|
| **Type** | Policy |
| **ID** | `slsa-source-scs-protected-refs` |
| **Assert mode** | AND |
| **Tenets** | 1 |
| **Enforce** | ON |

#### Context Values

| Name | Type | Required | Default |
|------|------|----------|---------|
| `alias` |  | no |  |
| `control` |  | no |  |

#### Tenets

##### Tenet: `01`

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

### Two-party review

Checks that changes are **agreed to by two trusted persons** before they land, a requirement from Source Level 4 on: [Two-party review](https://slsa.dev/spec/v1.2/source-requirements#two-party-review). It passes when the repository's source provenance lists the control `SLSA_SOURCE_SCS_TWO_PARTY_REVIEW`.

#### Overview

| Property | Value |
|----------|-------|
| **Type** | Policy |
| **ID** | `slsa-source-scs-two-party-review` |
| **Assert mode** | AND |
| **Tenets** | 1 |
| **Enforce** | ON |

#### Context Values

| Name | Type | Required | Default |
|------|------|----------|---------|
| `alias` |  | no |  |
| `control` |  | no |  |

#### Tenets

##### Tenet: `01`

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

