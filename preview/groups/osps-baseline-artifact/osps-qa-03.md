# Status Checks Before Merging

Automated status checks for commits MUST pass or be manually bypassed prior to merging into the primary branch.

Checked through the attested branch protection rules with the `snappy/branch-status-checks` policy.

The evidence is about the `main` branch, not the commit. The group gets from the commit to it through the repository named in the commit's [SLSA source provenance](https://github.com/slsa-framework/source-tool). When the commit has no source provenance, it reads the repository from its SBOM instead, in the same way.

This is the group for an artifact. Its evidence is about the commit the artifact was built from, so the group first gets from the artifact to that commit: through the artifact's [SLSA build provenance](https://slsa.dev/spec/v1.2/build-provenance), which names the commit among what the build resolved. When the artifact has no build provenance, it reads the commit from its SBOM instead, as the reference to the revision of the component the SBOM describes. The SBOM is read through protobom, so one in SPDX 2, SPDX 3 or CycloneDX is followed alike.

## Overview

| Property | Value |
|----------|-------|
| **Type** | PolicyGroup |
| **ID** | `OSPS-QA-03` |
| **Blocks** | 1 |
| **Enforce** | ON |

## Structure

```mermaid
flowchart TD
    G["📂 OSPS-QA-03"]
    G --> G_B0["⚡ Block 1"]
    G_B0 --> G_B0_P0["🛡️ Status Checks Required"]
```

## Block: `block-1` (assert: AND)

### Status Checks Required

Checks that **changes to the branch have to pass status checks before they merge**, by reading the rules GitHub applies to it, attested in a [snappy](https://github.com/carabiner-dev/snappy) snapshot of the branch rules.

The policy passes when the branch has the **Require status checks to pass** rule (`required_status_checks`). Which checks the rule requires is not read.

Only **rulesets** are read: the snapshot is of the rules GitHub applies to the branch from the rulesets of the repository and of its organization. A branch protected with the older branch protection rules alone has none, and fails.

#### Overview

| Property | Value |
|----------|-------|
| **Type** | Policy |
| **ID** | `SNAPPY-BRANCH-STATUS-CHECKS` |
| **Assert mode** | AND |
| **Tenets** | 1 |
| **Enforce** | ON |

#### Tenets

##### Tenet: `01`

**Attestation types:**
- `http://github.com/carabiner-dev/snappy/specs/github/branch-rules.yaml`
- `http://github.com/carabiner-dev/snappy/specs/branch-rules.yaml`

**Evaluation:**
```cel
has(predicates[0].data.values) ? predicates[0].data.values.exists(rule, rule.type == "required_status_checks") : false
```

**On pass:** Changes to the branch have to pass status checks.

**On fail:** The branch does not require status checks to pass.
**Guidance:** Create a ruleset that targets the branch, enable "Require status checks to pass" in it and add the checks a change has to pass. The older branch protection rules are not read.


