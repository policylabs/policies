# No Untrusted Input in Build Pipelines

The project's build and release pipelines MUST NOT permit untrusted input that allows access to privileged resources.

Checked through the attested OpenSSF Scorecard results with the `scorecard/dangerous-workflow` policy.

This is the group for an artifact. Its evidence is about the commit the artifact was built from, so the group first gets from the artifact to that commit: through the artifact's [SLSA build provenance](https://slsa.dev/spec/v1.2/build-provenance), which names the commit among what the build resolved. When the artifact has no build provenance, it reads the commit from its SBOM instead, as the reference to the revision of the component the SBOM describes. The SBOM is read through protobom, so one in SPDX 2, SPDX 3 or CycloneDX is followed alike.

## Overview

| Property | Value |
|----------|-------|
| **Type** | PolicyGroup |
| **ID** | `OSPS-BR-01` |
| **Blocks** | 1 |
| **Enforce** | ON |

## Structure

```mermaid
flowchart TD
    G["📂 OSPS-BR-01"]
    G --> G_B0["⚡ Block 1"]
    G_B0 --> G_B0_P0["🛡️ No Dangerous Workflows"]
```

## Block: `block-1` (assert: AND)

### No Dangerous Workflows

Checks that the project's **GitHub Actions workflows have no dangerous patterns**, by reading the `Dangerous-Workflow` check of the project's attested [OpenSSF Scorecard](https://scorecard.dev) results.

Scorecard looks for untrusted code checked out in privileged workflows (`pull_request_target`, `workflow_run`) and for untrusted input used in scripts. The check scores 10 when it finds neither and 0 when it finds any. The policy passes when the score of the check is at least the minimum.

The minimum is a context value, `minDangerousWorkflowScore`, **10** by default. As the check only scores 0 or 10, a lower minimum lets every project through.

The policy also fails when the results do not have the check, or when Scorecard could not decide it (a score of -1): results that say nothing of the check are not evidence that it passed.

#### Overview

| Property | Value |
|----------|-------|
| **Type** | Policy |
| **ID** | `SCORECARD-DANGEROURS-WF` |
| **Assert mode** | AND |
| **Tenets** | 1 |
| **Enforce** | ON |

#### Context Values

| Name | Type | Required | Default |
|------|------|----------|---------|
| `minDangerousWorkflowScore` | int | no | `10` |

#### Tenets

##### Tenet: `01-scorecard`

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


