# Merge Approvals Required

The version control system MUST require at least one non-author approval of changes before merging into the primary branch.

Checked through the attested OpenSSF Scorecard results with the `scorecard/code-review` policy.

This is the group for an artifact. Its evidence is about the commit the artifact was built from, so the group first gets from the artifact to that commit: through the artifact's [SLSA build provenance](https://slsa.dev/spec/v1.2/build-provenance), which names the commit among what the build resolved. When the artifact has no build provenance, it reads the commit from its SBOM instead, as the reference to the revision of the component the SBOM describes. The SBOM is read through protobom, so one in SPDX 2, SPDX 3 or CycloneDX is followed alike.

## Overview

| Property | Value |
|----------|-------|
| **Type** | PolicyGroup |
| **ID** | `OSPS-QA-07` |
| **Blocks** | 1 |
| **Enforce** | ON |

## Structure

```mermaid
flowchart TD
    G["📂 OSPS-QA-07"]
    G --> G_B0["⚡ Block 1"]
    G_B0 --> G_B0_P0["🛡️ Code Review Required"]
```

## Block: `block-1` (assert: AND)

### Code Review Required

Checks that **changes to the project are reviewed by someone else before they merge**, by reading the `Code-Review` check of the project's attested [OpenSSF Scorecard](https://scorecard.dev) results.

Scorecard looks at the last 30 or so changes and scores the check in steps:

| Score | The recent changes |
|---|---|
| 10 | all reviewed |
| 7 | changes by bots merged without review |
| 3 | one change by a person merged without review |
| 0 | several changes by people merged without review |

The policy passes when the score of the check is at least the minimum. It reads what was done, not what the repository requires: a rule that asks for reviews does not pass a project whose recent changes skipped it.

The minimum is a context value, `minCodeReviewScore`, **7** by default. That is every change by a person reviewed. Set it to 10 to ask the same of the changes by bots.

The policy also fails when the results do not have the check, or when Scorecard could not decide it (a score of -1): results that say nothing of the check are not evidence that it passed.

#### Overview

| Property | Value |
|----------|-------|
| **Type** | Policy |
| **ID** | `SCORECARD-CODE-REVIEW` |
| **Assert mode** | AND |
| **Tenets** | 1 |
| **Enforce** | ON |

#### Context Values

| Name | Type | Required | Default |
|------|------|----------|---------|
| `minCodeReviewScore` | int | no | `7` |

#### Tenets

##### Tenet: `01-scorecard`

**Attestation types:**
- `https://scorecard.dev/result/v0.1`

**Evaluation:**
```cel
size(outputs.codereview) > 0 && outputs.codereview.all(c, c.score >= int(context.minCodeReviewScore))
```

**Outputs:**
- `codereview`: `has(predicates[0].data.checks) ? predicates[0].data.checks.filter(c, c.name =...`

**On pass:** The Scorecard Code-Review check scores at least the minimum.

**On fail:** The Scorecard Code-Review check scores below the minimum, or the results do not have it.
**Guidance:** Have every pull request approved by someone other than its author before it merges, and require it with a branch rule. The score looks at the last 30 or so changes, so it recovers as reviewed changes merge. Then attest the Scorecard results again.


