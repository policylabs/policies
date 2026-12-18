# No Binary Artifacts

Checks that the repository has **no generated executables checked in**, by reading the `Binary-Artifacts` check of the project's attested [OpenSSF Scorecard](https://scorecard.dev) results.

Scorecard starts the check at 10 and takes a point off for each binary it finds, so 10 means it found none. The policy passes when the score of the check is at least the minimum.

The minimum is a context value, `minBinaryArtifactsScore`, **10** by default. Lower it to let a project keep some binaries: 8 allows two.

The policy also fails when the results do not have the check, or when Scorecard could not decide it (a score of -1): results that say nothing of the check are not evidence that it passed.

## Overview

| Property | Value |
|----------|-------|
| **Type** | Policy |
| **ID** | `SCORECARD-BINARY-ARTIFACTS` |
| **Assert mode** | AND |
| **Tenets** | 1 |
| **Enforce** | ON |

## Context Values

| Name | Type | Required | Default |
|------|------|----------|---------|
| `minBinaryArtifactsScore` | int | no | `10` |

## Structure

```mermaid
flowchart TD
    subgraph inputs["Inputs"]
        A0["📄 https://scorecard.dev/result/v0.1"]
        C0["⚙️ minBinaryArtifactsScore: int = 10"]
    end
    P["🛡️ No Binary Artifacts"]
    inputs --> P
    P --> P_T0["📋 01-scorecard<br/>scorecard.dev/result/v0.1"]
```

## Tenets

### Tenet: `01-scorecard`

**Attestation types:**
- `https://scorecard.dev/result/v0.1`

**Evaluation:**
```cel
size(outputs.bin_artifacts_checks) > 0 && outputs.bin_artifacts_checks.all(c, c.score >= int(context.minBinaryArtifactsScore))
```

**Outputs:**
- `bin_artifacts_checks`: `has(predicates[0].data.checks) ? predicates[0].data.checks.filter(c, c.name =...`

**On pass:** The Scorecard Binary-Artifacts check scores at least the minimum.

**On fail:** The Scorecard Binary-Artifacts check scores below the minimum, or the results do not have it.
**Guidance:** Remove the executables checked into the repository and build them from source, then attest the Scorecard results again. The check's details in the Scorecard results list the files.

