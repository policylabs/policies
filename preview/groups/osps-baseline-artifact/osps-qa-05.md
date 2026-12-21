# No Executables in the Codebase

The version control system MUST NOT contain generated executable artifacts.

Checked through the attested OpenSSF Scorecard results with the `scorecard/binary-artifacts` policy.

This is the group for an artifact. Its evidence is about the commit the artifact was built from, so the group first gets from the artifact to that commit: through the artifact's [SLSA build provenance](https://slsa.dev/spec/v1.2/build-provenance), which names the commit among what the build resolved. When the artifact has no build provenance, it reads the commit from its SBOM instead, as the reference to the revision of the component the SBOM describes. The SBOM is read through protobom, so one in SPDX 2, SPDX 3 or CycloneDX is followed alike.

## Overview

| Property | Value |
|----------|-------|
| **Type** | PolicyGroup |
| **ID** | `OSPS-QA-05` |
| **Blocks** | 1 |
| **Enforce** | ON |

## Structure

```mermaid
flowchart TD
    G["📂 OSPS-QA-05"]
    G --> G_B0["⚡ Block 1"]
    G_B0 --> G_B0_P0["🛡️ No Binary Artifacts"]
```

## Block: `block-1` (assert: AND)

### No Binary Artifacts

Checks that the repository has **no generated executables checked in**, by reading the `Binary-Artifacts` check of the project's attested [OpenSSF Scorecard](https://scorecard.dev) results.

Scorecard starts the check at 10 and takes a point off for each binary it finds, so 10 means it found none. The policy passes when the score of the check is at least the minimum.

The minimum is a context value, `minBinaryArtifactsScore`, **10** by default. Lower it to let a project keep some binaries: 8 allows two.

The policy also fails when the results do not have the check, or when Scorecard could not decide it (a score of -1): results that say nothing of the check are not evidence that it passed.

#### Overview

| Property | Value |
|----------|-------|
| **Type** | Policy |
| **ID** | `SCORECARD-BINARY-ARTIFACTS` |
| **Assert mode** | AND |
| **Tenets** | 1 |
| **Enforce** | ON |

#### Context Values

| Name | Type | Required | Default |
|------|------|----------|---------|
| `minBinaryArtifactsScore` | int | no | `10` |

#### Tenets

##### Tenet: `01-scorecard`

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


