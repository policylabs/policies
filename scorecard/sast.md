# SAST Tooling in Use

Checks that the project **runs a static analysis (SAST) tool on its code**, by reading the `SAST` check of the project's attested [OpenSSF Scorecard](https://scorecard.dev) results.

Scorecard looks for a CodeQL workflow and for known tools, such as CodeQL and SonarCloud, running on the recent pull requests. It scores 10 when a tool ran on every recent change, at least 7 when CodeQL is set up in a workflow but did not run on all of them, and less when no tool is set up and only some changes were analyzed. The policy passes when the score of the check is at least the minimum.

Scorecard only knows some tools: a project that uses another one can score low here.

The minimum is a context value, `minSASTScore`, **7** by default. That is a tool set up. Set it to 10 to ask that it ran on every recent change.

The policy also fails when the results do not have the check, or when Scorecard could not decide it (a score of -1): results that say nothing of the check are not evidence that it passed.

## Overview

| Property | Value |
|----------|-------|
| **Type** | Policy |
| **ID** | `SCORECARD-SAST` |
| **Assert mode** | AND |
| **Tenets** | 1 |
| **Enforce** | ON |

## Context Values

| Name | Type | Required | Default |
|------|------|----------|---------|
| `minSASTScore` | int | no | `7` |

## Structure

```mermaid
flowchart TD
    subgraph inputs["Inputs"]
        A0["📄 https://scorecard.dev/result/v0.1"]
        C0["⚙️ minSASTScore: int = 7"]
    end
    P["🛡️ SAST Tooling in Use"]
    inputs --> P
    P --> P_T0["📋 01-scorecard<br/>scorecard.dev/result/v0.1"]
```

## Tenets

### Tenet: `01-scorecard`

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

