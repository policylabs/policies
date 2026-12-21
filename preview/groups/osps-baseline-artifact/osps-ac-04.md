# Least Privilege for CI/CD Pipelines

The project's permissions in CI/CD pipelines MUST follow the principle of least privilege.

Checked through the attested OpenSSF Scorecard results with the `scorecard/token-permissions` policy.

This is the group for an artifact. Its evidence is about the commit the artifact was built from, so the group first gets from the artifact to that commit: through the artifact's [SLSA build provenance](https://slsa.dev/spec/v1.2/build-provenance), which names the commit among what the build resolved. When the artifact has no build provenance, it reads the commit from its SBOM instead, as the reference to the revision of the component the SBOM describes. The SBOM is read through protobom, so one in SPDX 2, SPDX 3 or CycloneDX is followed alike.

## Overview

| Property | Value |
|----------|-------|
| **Type** | PolicyGroup |
| **ID** | `OSPS-AC-04` |
| **Blocks** | 1 |
| **Enforce** | ON |

## Structure

```mermaid
flowchart TD
    G["📂 OSPS-AC-04"]
    G --> G_B0["⚡ Block 1"]
    G_B0 --> G_B0_P0["🛡️ Least Privilege Tokens"]
```

## Block: `block-1` (assert: AND)

### Least Privilege Tokens

Checks that the project's **workflows run with the least privileges they need**, by reading the `Token-Permissions` check of the project's attested [OpenSSF Scorecard](https://scorecard.dev) results.

Scorecard scores 10 when every workflow sets its permissions read-only at the top and declares the write permissions it needs in each job. It scores 9 when every job declares its permissions but the top of the workflow does not, which is as safe today. Below that a workflow has write permissions it did not ask for by job. The policy passes when the score of the check is at least the minimum.

The minimum is a context value, `minTokenPermissionsScore`, **9** by default.

The policy also fails when the results do not have the check, or when Scorecard could not decide it (a score of -1): results that say nothing of the check are not evidence that it passed.

The policy is **not enforced**: when it fails the result is a soft failure, reported and not counted against the project.

#### Overview

| Property | Value |
|----------|-------|
| **Type** | Policy |
| **ID** | `SCORECARD-TOKEN-PERMISSIONS` |
| **Assert mode** | AND |
| **Tenets** | 1 |
| **Enforce** | OFF |

#### Context Values

| Name | Type | Required | Default |
|------|------|----------|---------|
| `minTokenPermissionsScore` | int | no | `9` |

#### Tenets

##### Tenet: `01-scorecard`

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


