# Status Checks Required

Checks that **changes to the branch have to pass status checks before they merge**, by reading the rules GitHub applies to it, attested in a [snappy](https://github.com/carabiner-dev/snappy) snapshot of the branch rules.

The policy passes when the branch has the **Require status checks to pass** rule (`required_status_checks`). Which checks the rule requires is not read.

Only **rulesets** are read: the snapshot is of the rules GitHub applies to the branch from the rulesets of the repository and of its organization. A branch protected with the older branch protection rules alone has none, and fails.

## Overview

| Property | Value |
|----------|-------|
| **Type** | Policy |
| **ID** | `SNAPPY-BRANCH-STATUS-CHECKS` |
| **Assert mode** | AND |
| **Tenets** | 1 |
| **Enforce** | ON |

## Structure

```mermaid
flowchart TD
    subgraph inputs["Inputs"]
        A0["📄 http://github.com/carabiner-dev/snappy/specs/branch-rules.yaml"]
        A1["📄 http://github.com/carabiner-dev/snappy/specs/github/branch-rules.yaml"]
    end
    P["🛡️ Status Checks Required"]
    inputs --> P
    P --> P_T0["📋 01<br/>github.com/carabiner-dev/snappy/specs/github/branch-rules.yaml, github.com/carabiner-dev/snappy/specs/branch-rules.yaml"]
```

## Tenets

### Tenet: `01`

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

