# Artifact Belongs to a Release

Passes when the subject artifact is one of the artifacts of a
release as the release now stands, and fails for an artifact no
release lists or one a release has since dropped.

The subject is the **artifact**, by its sha256. A release is
attested again each time it changes
(`https://carabiner.dev/release/v0`): cut, edited, an artifact
added or removed. Each statement lists the artifacts the release
had then, as subjects and in its predicate, and for one release
`name` the statement with the latest `modifiedAt` is the
release. Looking the artifact up finds only the statements that
list it, never a later one that does not, so what it finds is
not judged. The policy takes one hop instead: from the statement
found by the artifact to the commit the release was cut at,
which every statement of the release has as a subject. There the
`latest` transformer keeps the newest statement of each release
name, and the tenet requires the artifact to be listed in one of
them.

A release whose statement names no commit (`revision`) cannot be
followed: the verification ends in an error, not in a verdict.

## Verifying

```
ampel verify --subject-hash sha256:<artifact digest> \\
    -c <collector holding the release attestations> \\
    -p git+https://github.com/policylabs/policies#release/release-artifact-current.json
```

## Overview

| Property | Value |
|----------|-------|
| **Type** | Policy |
| **ID** | `release-artifact-current` |
| **Assert mode** | AND |
| **Tenets** | 1 |
| **Enforce** | ON |

## Structure

```mermaid
flowchart TD
    subgraph inputs["Inputs"]
        A0["📄 https://carabiner.dev/release/v0"]
        L0["⛓️ https://carabiner.dev/release/v0<br/>#quot;gitCommit:#quot; + predicate.data.revision.substring(predicate.data.revision.last..."]
    end
    P["🛡️ Artifact Belongs to a Release"]
    inputs --> P
    P --> P_T0["📋 listed-in-latest"]
```

## Tenets

### Tenet: `listed-in-latest`

**Evaluation:**
```cel
predicates.exists(p, p.data.artifacts.exists(a,
    a.digest.sha256 == chain[0].source.digest.sha256))
```

**On pass:** The artifact is listed in the latest statement of a release

**On fail:** No release lists the artifact as it now stands
**Guidance:** The artifact must be among the artifacts of the latest release attestation of a release cut at the same commit. An artifact a release once listed and no longer does was removed from that release.

