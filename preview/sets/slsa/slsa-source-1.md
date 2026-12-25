# SLSA Source Level 1

Checks a commit against the requirements of **[SLSA Source Level 1](https://slsa.dev/spec/v1.2/source-requirements): Version controlled**, by reading the source provenance the [SLSA source tool](https://github.com/slsa-framework/source-tool) attests for it.

The tool lists in the provenance each control of the Source track it found enforced when the commit landed. The set asks for the 5 controls the level requires, one policy each: every one references the same policy, which looks for one control, and names its control. Each is mapped to the control it answers, framework `SLSA`, class `SOURCE`, so its result reads as the control's identifier in the tool and in the Carabiner platform's framework (`SLSA_SOURCE_SCS_CONTINUITY`).

This is the next version of the set: it reads its policy from the tree it is in, where the one in the main tree embeds it as it was at a commit.

The set **fails** when a control of the level is missing from the provenance, and when the commit has no source provenance. It trusts what the provenance says: who signed it is for the verifier to pin.

## Overview

| Property | Value |
|----------|-------|
| **Type** | PolicySet |
| **ID** | `slsa-source-1` |
| **Enforce** | ON |
| **Policies** | 5 |

## Structure

```mermaid
flowchart TD
    S["📦 slsa-source-1"]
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

