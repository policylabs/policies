# Tests Pass

Checks that **the tests of the artifact were run and passed**, by reading an attested test run in the in-toto [test result](https://github.com/in-toto/attestation/blob/main/spec/predicates/test-result.md) format.

The policy passes when there is a test result of the artifact and:

- its overall `result` is `PASSED`, and
- it lists no failed tests (`failedTests`).

A run that ended with warnings (`WARNED`) or failures (`FAILED`) fails the policy. The `result` is read in any case, and `pass` is taken as `PASSED`: some tools write it that way.

Which tests ran is not read: a run with a single test passes as one with a thousand does. When there are several test results of the artifact, the first is read.

## Overview

| Property | Value |
|----------|-------|
| **Type** | Policy |
| **ID** | `test-results-pass` |
| **Assert mode** | AND |
| **Tenets** | 2 |
| **Enforce** | ON |

## Structure

```mermaid
flowchart TD
    subgraph inputs["Inputs"]
        A0["📄 https://in-toto.io/attestation/test-result/v0.1"]
    end
    P["🛡️ Tests Pass"]
    inputs --> P
    P --> P_M{"ALL tenets must pass"}
    P_M --> P_T0["📋 01a<br/>in-toto.io/attestation/test-result/v0.1"]
    P_M --> P_T1["📋 01b<br/>in-toto.io/attestation/test-result/v0.1"]
```

## Tenets

### Tenet: `01a`

**Attestation types:**
- `https://in-toto.io/attestation/test-result/v0.1`

**Evaluation:**
```cel
size(predicates) > 0
```

**On pass:** Found an attested test run of the artifact.

**On fail:** No attested test run of the artifact was found.
**Guidance:** Run the tests of the project in CI and publish their result in an in-toto test result attestation, with a tool such as beaker.

### Tenet: `01b`

**Attestation types:**
- `https://in-toto.io/attestation/test-result/v0.1`

**Evaluation:**
```cel
outputs.result in ['passed', 'pass'] && outputs.failed == 0
```

**Outputs:**
- `failed`: `has(predicates[0].data.failedTests) ? size(predicates[0].data.failedTests) : 0`
- `result`: `has(predicates[0].data.result) ? predicates[0].data.result.lowerAscii() : '' `

**On pass:** The attested test run passed, with no failed tests.

**On fail:** The attested test run did not pass, or it lists failed tests.
**Guidance:** Fix the tests that fail and run them again. The failedTests field of the attestation names them.

