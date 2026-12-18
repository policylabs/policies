# Protect the Primary Branch

The project's version control system MUST prevent unintentional modification of the primary branch.

Checked through the attested branch protection rules with the `snappy/branch-branch-protection` policy, which requires force pushes to be blocked and deletion to be restricted on the branch.

The evidence is about the `main` branch, not the commit. The group gets from the commit to it in one of two ways, and either is enough: the repository named in the commit's [SLSA source provenance](https://github.com/slsa-framework/source-tool), or the one named in its SPDX SBOM, as the reference to the repository of the package the SBOM describes.

## Overview

| Property | Value |
|----------|-------|
| **Type** | PolicyGroup |
| **ID** | `OSPS-AC-03` |
| **Blocks** | 1 |
| **Enforce** | ON |

## Structure

```mermaid
flowchart TD
    G["📂 OSPS-AC-03"]
    G --> G_B0{"⚡ Block 1<br/>ANY policy passing suffices"}
    G_B0 --> G_B0_P0["🛡️ Branch Protection Enabled"]
    G_B0 --> G_B0_P1["🛡️ Branch Protection Enabled"]
```

## Block: `block-1` (assert: OR)

### Branch Protection Enabled

Checks that the **branch is protected from force pushes and from deletion**, by reading the rules GitHub applies to it, attested in a [snappy](https://github.com/carabiner-dev/snappy) snapshot of the branch rules.

The policy passes when the branch has both rules:

- **Block force pushes** (`non_fast_forward`)
- **Restrict deletions** (`deletion`)

and fails when one is missing or when there is no snapshot of the rules of the branch.

Only **rulesets** are read: the snapshot is of the rules GitHub applies to the branch from the rulesets of the repository and of its organization. A branch protected with the older branch protection rules alone has none, and fails.

#### Overview

| Property | Value |
|----------|-------|
| **Type** | Policy |
| **ID** | `SNAPPY-BRANCH-PROTECTION` |
| **Assert mode** | AND |
| **Tenets** | 3 |
| **Enforce** | ON |

#### Tenets

##### Tenet: `00`

**Attestation types:**
- `http://github.com/carabiner-dev/snappy/specs/github/branch-rules.yaml`
- `http://github.com/carabiner-dev/snappy/specs/branch-rules.yaml`

**Evaluation:**
```cel
size(predicates) > 0
```

**On pass:** Found an attested snapshot of the rules of the branch.

**On fail:** No attested snapshot of the rules of the branch was found.
**Guidance:** Take a snapshot of the branch rules with snappy (the github/branch-rules spec) and publish it in an attestation.

##### Tenet: `01`

**Attestation types:**
- `http://github.com/carabiner-dev/snappy/specs/github/branch-rules.yaml`
- `http://github.com/carabiner-dev/snappy/specs/branch-rules.yaml`

**Evaluation:**
```cel
has(predicates[0].data.values) ? predicates[0].data.values.exists(rule, rule.type == "non_fast_forward") : false
```

**On pass:** Force pushes to the branch are blocked.

**On fail:** Force pushes to the branch are not blocked.
**Guidance:** Create a ruleset that targets the branch and enable "Block force pushes" in it. The older branch protection rules are not read.

##### Tenet: `02`

**Attestation types:**
- `http://github.com/carabiner-dev/snappy/specs/github/branch-rules.yaml`
- `http://github.com/carabiner-dev/snappy/specs/branch-rules.yaml`

**Evaluation:**
```cel
has(predicates[0].data.values) ? predicates[0].data.values.exists(rule, rule.type == "deletion") : false
```

**On pass:** The branch is protected from deletion.

**On fail:** The branch is not protected from deletion.
**Guidance:** Create a ruleset that targets the branch and enable "Restrict deletions" in it. The older branch protection rules are not read.

### Branch Protection Enabled

Checks that the **branch is protected from force pushes and from deletion**, by reading the rules GitHub applies to it, attested in a [snappy](https://github.com/carabiner-dev/snappy) snapshot of the branch rules.

The policy passes when the branch has both rules:

- **Block force pushes** (`non_fast_forward`)
- **Restrict deletions** (`deletion`)

and fails when one is missing or when there is no snapshot of the rules of the branch.

Only **rulesets** are read: the snapshot is of the rules GitHub applies to the branch from the rulesets of the repository and of its organization. A branch protected with the older branch protection rules alone has none, and fails.

#### Overview

| Property | Value |
|----------|-------|
| **Type** | Policy |
| **ID** | `SNAPPY-BRANCH-PROTECTION-SBOM` |
| **Assert mode** | AND |
| **Tenets** | 3 |
| **Enforce** | ON |

#### Tenets

##### Tenet: `00`

**Attestation types:**
- `http://github.com/carabiner-dev/snappy/specs/github/branch-rules.yaml`
- `http://github.com/carabiner-dev/snappy/specs/branch-rules.yaml`

**Evaluation:**
```cel
size(predicates) > 0
```

**On pass:** Found an attested snapshot of the rules of the branch.

**On fail:** No attested snapshot of the rules of the branch was found.
**Guidance:** Take a snapshot of the branch rules with snappy (the github/branch-rules spec) and publish it in an attestation.

##### Tenet: `01`

**Attestation types:**
- `http://github.com/carabiner-dev/snappy/specs/github/branch-rules.yaml`
- `http://github.com/carabiner-dev/snappy/specs/branch-rules.yaml`

**Evaluation:**
```cel
has(predicates[0].data.values) ? predicates[0].data.values.exists(rule, rule.type == "non_fast_forward") : false
```

**On pass:** Force pushes to the branch are blocked.

**On fail:** Force pushes to the branch are not blocked.
**Guidance:** Create a ruleset that targets the branch and enable "Block force pushes" in it. The older branch protection rules are not read.

##### Tenet: `02`

**Attestation types:**
- `http://github.com/carabiner-dev/snappy/specs/github/branch-rules.yaml`
- `http://github.com/carabiner-dev/snappy/specs/branch-rules.yaml`

**Evaluation:**
```cel
has(predicates[0].data.values) ? predicates[0].data.values.exists(rule, rule.type == "deletion") : false
```

**On pass:** The branch is protected from deletion.

**On fail:** The branch is not protected from deletion.
**Guidance:** Create a ruleset that targets the branch and enable "Restrict deletions" in it. The older branch protection rules are not read.


