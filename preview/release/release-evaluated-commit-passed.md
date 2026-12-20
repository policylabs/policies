# Release Policies Passed on the Evaluated Commit

Passes when the commit the release policies were evaluated on, the
pull request's head, carries an AMPEL results attestation whose
verdict is PASS, signed by the releaser.

The subject is the tagged commit; the evaluation results live on
the head. The policy reaches the head through git wherever git can
give it: for a merge commit the evaluated head is the merge's
second parent, read from the tagged commit's own attestation
(`https://carabiner.dev/git/commit/v0`). A squash or a rebase
rewrites history and leaves no link, so for those the chain reads
the tag's `Evaluated-Commit` trailer, the one place the trailer
is load-bearing. `Merge-Strategy` says which path applies. The
tenet then reads the results attestation
(`https://carabiner.dev/ampel/resultset/v0`) the releaser stored
for the head and requires a PASS verdict signed by the releaser
named in the `releaser` and `releaser_issuer` context values.
The head may no longer be on any branch, so the collectors must
reach it: the git collector fetches it on demand, the dynamic note
collector serves its note by sha.

## The releaser, as it is written

The signer is matched with `signedBy` (AMPEL v1.6), as a signer
in an allowlist is: the scheme of the identity is matched
whatever its case. A Carabiner service account can be given as
`serviceAccount:carabiner-source@ORG.auth.carabiner.dev` though
the certificate holds `serviceaccount:...`. The policy this one
is to replace compares the two as text.

## Overview

| Property | Value |
|----------|-------|
| **Type** | Policy |
| **ID** | `release-evaluated-commit-passed` |
| **Assert mode** | AND |
| **Tenets** | 1 |
| **Enforce** | ON |

## Context Values

| Name | Type | Required | Default |
|------|------|----------|---------|
| `releaser` |  | **yes** | `` |
| `releaser_issuer` |  | **yes** | `` |

## Structure

```mermaid
flowchart TD
    subgraph inputs["Inputs"]
        A0["📄 https://carabiner.dev/ampel/resultset/v0"]
        C0["⚙️ releaser (required) = #quot;#quot;"]
        C1["⚙️ releaser_issuer (required) = #quot;#quot;"]
        L0["⛓️ https://carabiner.dev/git/tag/v0<br/>predicate.data.trailers[#quot;Merge-Strategy#quot;][0] == #quot;merge#quot; ? #quot;sha1:#quot; + subje..."]
        L1["⛓️ https://carabiner.dev/git/commit/v0<br/>chain[0].predicate.data.trailers[#quot;Merge-Strategy#quot;][0] == #quot;merge#quot; ? #quot;sha1:..."]
    end
    P["🛡️ Release Policies Passed on the Evaluated Commit"]
    inputs --> P
    P --> P_T0["📋 results-pass"]
```

## Tenets

### Tenet: `results-pass`

**Evaluation:**
```cel
predicates.exists(p, p.data.status == "PASS" && size(p.data.results) > 0 &&
    p.verification.signedBy(
        "sigstore::" + context.releaser_issuer + "::" + context.releaser))
```

**On pass:** The release policies passed on the evaluated commit, as the releaser recorded

**On fail:** No passing results attestation from the releaser for the evaluated commit
**Guidance:** The commit the release policies were evaluated on must carry a results attestation with at least one result and a PASS verdict, signed by the releaser given as the releaser and releaser_issuer context values.

