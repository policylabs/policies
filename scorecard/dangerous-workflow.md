# No Dangerous Workflows

Checks that the project's **GitHub Actions workflows have no dangerous patterns**, by reading the `Dangerous-Workflow` check of the project's attested [OpenSSF Scorecard](https://scorecard.dev) results.

Scorecard looks for untrusted code checked out in privileged workflows (`pull_request_target`, `workflow_run`) and for untrusted input used in scripts. The check scores 10 when it finds neither and 0 when it finds any. The policy passes when the score of the check is at least the minimum.

The minimum is a context value, `minDangerousWorkflowScore`, **10** by default. As the check only scores 0 or 10, a lower minimum lets every project through.

The policy also fails when the results do not have the check, or when Scorecard could not decide it (a score of -1): results that say nothing of the check are not evidence that it passed.

## Overview

| Property | Value |
|----------|-------|
| **Type** | Policy |
| **ID** | `SCORECARD-DANGEROURS-WF` |
| **Assert mode** | AND |
| **Tenets** | 1 |
| **Enforce** | ON |

## Context Values

| Name | Type | Required | Default |
|------|------|----------|---------|
| `minDangerousWorkflowScore` | int | no | `10` |

## Structure

```mermaid
flowchart TD
    subgraph inputs["Inputs"]
        A0["📄 https://scorecard.dev/result/v0.1"]
        C0["⚙️ minDangerousWorkflowScore: int = 10"]
    end
    P["🛡️ No Dangerous Workflows"]
    inputs --> P
    P --> P_T0["📋 01-scorecard<br/>scorecard.dev/result/v0.1"]
```

## Tenets

### Tenet: `01-scorecard`

**Attestation types:**
- `https://scorecard.dev/result/v0.1`

**Evaluation:**
```cel
size(outputs.dangerous_workflow_checks) > 0 && outputs.dangerous_workflow_checks.all(c, c.score >= int(context.minDangerousWorkflowScore))
```

**Outputs:**
- `dangerous_workflow_checks`: `has(predicates[0].data.checks) ? predicates[0].data.checks.filter(c, c.name =...`

**On pass:** The Scorecard Dangerous-Workflow check scores at least the minimum.

**On fail:** The Scorecard Dangerous-Workflow check scores below the minimum, or the results do not have it.
**Guidance:** Fix the workflows Scorecard reports: do not check out the code of a pull request in a pull_request_target or workflow_run workflow, and do not use untrusted values such as an issue title in a script. Then attest the Scorecard results again.

