# Least Privilege Tokens

Checks that the project's **workflows run with the least privileges they need**, by reading the `Token-Permissions` check of the project's attested [OpenSSF Scorecard](https://scorecard.dev) results.

Scorecard scores 10 when every workflow sets its permissions read-only at the top and declares the write permissions it needs in each job. It scores 9 when every job declares its permissions but the top of the workflow does not, which is as safe today. Below that a workflow has write permissions it did not ask for by job. The policy passes when the score of the check is at least the minimum.

The minimum is a context value, `minTokenPermissionsScore`, **9** by default.

The policy also fails when the results do not have the check, or when Scorecard could not decide it (a score of -1): results that say nothing of the check are not evidence that it passed.

The policy is **not enforced**: when it fails the result is a soft failure, reported and not counted against the project.

## Overview

| Property | Value |
|----------|-------|
| **Type** | Policy |
| **ID** | `SCORECARD-TOKEN-PERMISSIONS` |
| **Assert mode** | AND |
| **Tenets** | 1 |
| **Enforce** | OFF |

## Context Values

| Name | Type | Required | Default |
|------|------|----------|---------|
| `minTokenPermissionsScore` | int | no | `9` |

## Structure

```mermaid
flowchart TD
    subgraph inputs["Inputs"]
        A0["📄 https://scorecard.dev/result/v0.1"]
        C0["⚙️ minTokenPermissionsScore: int = 9"]
    end
    P["🛡️ Least Privilege Tokens"]
    inputs --> P
    P --> P_T0["📋 01-scorecard<br/>scorecard.dev/result/v0.1"]
```

## Tenets

### Tenet: `01-scorecard`

**Attestation types:**
- `https://scorecard.dev/result/v0.1`

**Evaluation:**
```cel
size(outputs.perms) > 0 && outputs.perms.all(c, c.score >= int(context.minTokenPermissionsScore))
```

**Outputs:**
- `perms`: `has(predicates[0].data.checks) ? predicates[0].data.checks.filter(c, c.name =...`

**On pass:** The Scorecard Token-Permissions check scores at least the minimum.

**On fail:** The Scorecard Token-Permissions check scores below the minimum, or the results do not have it.
**Guidance:** Set `permissions: read-all` or `permissions: {}` at the top of each workflow and give each job only the write permissions it needs. Then attest the Scorecard results again.

