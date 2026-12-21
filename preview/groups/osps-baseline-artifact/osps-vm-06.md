# Application Security Testing Enforced

The project MUST publish and enforce an application security testing policy, with a threshold for the remediation of SAST findings.

Checked through the attested OpenSSF Scorecard results with the `scorecard/sast` policy.

This is the group for an artifact. Its evidence is about the commit the artifact was built from, so the group first gets from the artifact to that commit: through the artifact's [SLSA build provenance](https://slsa.dev/spec/v1.2/build-provenance), which names the commit among what the build resolved. When the artifact has no build provenance, it reads the commit from its SBOM instead, as the reference to the revision of the component the SBOM describes. The SBOM is read through protobom, so one in SPDX 2, SPDX 3 or CycloneDX is followed alike.

## Overview

| Property | Value |
|----------|-------|
| **Type** | PolicyGroup |
| **ID** | `OSPS-VM-06` |
| **Blocks** | 1 |
| **Enforce** | ON |

## Structure

```mermaid
flowchart TD
    G["📂 OSPS-VM-06"]
    G --> G_B0["⚡ Block 1"]
    G_B0 --> G_B0_P0["🛡️ SAST Tooling in Use"]
```

## Block: `block-1` (assert: AND)

### SAST Tooling in Use

Checks that the project **runs a static analysis (SAST) tool on its code**, by reading the `SAST` check of the project's attested [OpenSSF Scorecard](https://scorecard.dev) results.

Scorecard looks for a CodeQL workflow and for known tools, such as CodeQL and SonarCloud, running on the recent pull requests. It scores 10 when a tool ran on every recent change, at least 7 when CodeQL is set up in a workflow but did not run on all of them, and less when no tool is set up and only some changes were analyzed. The policy passes when the score of the check is at least the minimum.

Scorecard only knows some tools: a project that uses another one can score low here.

The minimum is a context value, `minSASTScore`, **7** by default. That is a tool set up. Set it to 10 to ask that it ran on every recent change.

The policy also fails when the results do not have the check, or when Scorecard could not decide it (a score of -1): results that say nothing of the check are not evidence that it passed.

#### Overview

| Property | Value |
|----------|-------|
| **Type** | Policy |
| **ID** | `SCORECARD-SAST` |
| **Assert mode** | AND |
| **Tenets** | 1 |
| **Enforce** | ON |

#### Context Values

| Name | Type | Required | Default |
|------|------|----------|---------|
| `minSASTScore` | int | no | `7` |

#### Tenets

##### Tenet: `01-scorecard`

**Attestation types:**
- `https://scorecard.dev/result/v0.1`

**Evaluation:**
```cel
size(outputs.sast) > 0 && outputs.sast.all(c, c.score >= int(context.minSASTScore))
```

**Outputs:**
- `sast`: `has(predicates[0].data.checks) ? predicates[0].data.checks.filter(c, c.name =...`

**On pass:** The Scorecard SAST check scores at least the minimum.

**On fail:** The Scorecard SAST check scores below the minimum, or the results do not have it.
**Guidance:** Set up a static analysis tool that Scorecard knows, such as CodeQL with github/codeql-action, to run on every pull request. Then attest the Scorecard results again.


