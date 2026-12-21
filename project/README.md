# Policies about a project

Most directories here are named after the evidence their policies read: an
SBOM, a scorecard, a Security Insights file. The policies in this one are
named after what they establish. Each states **one fact about a project**
and reads it from whichever document describes it.

A project is described in more than one place. Its SBOM, its Security
Insights file and the provenance of its source can all say where its
repository is, what its home page is or where it is downloaded from. A
policy that reads only one of them fails every project that publishes
another. A policy here reads them all.

## How these policies treat their evidence

- **Any of the documents is enough.** The policy runs on whichever are
  attested about the subject.
- **What is there is checked.** With more than one, each has to hold: a
  document that passes does not make up for one that fails.
- **With none, the policy fails**, and says which documents it could have
  read.

## How they are written

The policy lists the predicate types of every document it reads, once, for
all its tenets. It has a tenet for each kind of document. Every tenet is
given whatever was found, judges the documents of its own kind and passes
when there are none. As the tenets are all required, the three rules above
follow.

Had each tenet listed only its own type, it would fail for lack of
attestations whenever its document was not published.

A policy that reads a single kind of evidence belongs in the directory of
that evidence, not here.

## Policies

<!-- policyctl:index:policies:begin -->
| ID | Name | Version | Predicate types |
|----|------|---------|-----------------|
| [`project-encrypted-channels`](encrypted-channels.md) | Encrypted Project Channels |  | `https://cyclonedx.org/bom`<br>`https://github.com/ossf/security-insights-spec`<br>`https://spdx.dev/Document` |
<!-- policyctl:index:policies:end -->
