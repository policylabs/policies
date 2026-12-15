# Repository Released Recently

Passes when the repository published a release that is not a
pre-release within the last `max_age_days` days, and fails when
too long has passed since its last one.

The subject is the **repository as a whole**: its name, host and
path as in `github.com/acme/widgets`, whose sha256 is the digest
to verify. Every release attestation
(`https://carabiner.dev/release/v0`) of the repository has that
subject, so looking it up finds them all, each release once per
time it was attested. The tenet asks whether **some** release
was published recently enough, not which one is the latest, so
the statements need no ordering and a release attested again
changes nothing: its `publishedAt` does not move.

The clock is the evaluation's: `publishedAt` is compared with
the moment the verification run started (`ampel.started()`).
The attestation says when a release happened and nothing about
now, so the same evidence passes today and fails once the limit
has gone by. Pre-releases do not count, and neither does a
release dated after the run started.

## Verifying

```
ampel verify --subject-hash sha256:$(printf %s github.com/ORG/REPO | sha256sum | cut -d' ' -f1) \\
    -c <collector holding the release attestations> \\
    -p git+https://github.com/policylabs/policies#release/release-freshness.json \\
    --context max_age_days:90
```

## Overview

| Property | Value |
|----------|-------|
| **Type** | Policy |
| **ID** | `release-freshness` |
| **Assert mode** | AND |
| **Tenets** | 1 |
| **Enforce** | ON |

## Context Values

| Name | Type | Required | Default |
|------|------|----------|---------|
| `max_age_days` |  | no | `90` |

## Structure

```mermaid
flowchart TD
    subgraph inputs["Inputs"]
        A0["📄 https://carabiner.dev/release/v0"]
        C0["⚙️ max_age_days = 90"]
    end
    P["🛡️ Repository Released Recently"]
    inputs --> P
    P --> P_T0["📋 released-recently"]
```

## Tenets

### Tenet: `released-recently`

**Evaluation:**
```cel
predicates.exists(p,
    !(has(p.data.prerelease) && p.data.prerelease) &&
    timestamp(p.data.publishedAt) <= ampel.started() &&
    timestamp(p.data.publishedAt) >= ampel.started() - duration(string(int(context.max_age_days) * 24) + "h"))
```

**On pass:** The repository published a release within the limit

**On fail:** The repository has not published a release within the limit
**Guidance:** Publish a release that is not a pre-release. The limit is the max_age_days context value, counted back from when the verification runs; a repository with no release attestation at all fails too.

