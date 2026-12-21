# Contributing to the AMPEL Community Policies

Thank you for helping make these policies better! New policies, policy sets,
policy groups, fixes, tests and documentation improvements are all welcome.
Open an issue to discuss an idea, or go straight to a pull request.

This guide covers what a pull request needs to pass review and CI.

## The short version

1. Edit the `.hjson` source, never the generated `.json` or `.md` next to it.
2. Run `make json docs` to regenerate the JSON twins and the documentation.
3. Run `go test ./...`.
4. Commit the source and every generated file together, signed off
   (`git commit -s`).

A policy has to work with every supported version of AMPEL, not only the
latest. See [AMPEL versions](#ampel-versions) before using a new feature.

## What you need

- [Go](https://go.dev/dl/), at the version in [`go.mod`](go.mod) or newer.
- `make` and `git`.

Nothing else needs installing. The compiler and documentation generator,
`policyctl`, runs with `go tool` at the version pinned in `go.mod`.

## Sources and generated files

Every policy, policy set and policy group is written in
[HJSON](https://hjson.github.io/), and two files are generated from it:

| File | What it is | Edit it? |
|------|------------|----------|
| `name.hjson` | The source | Yes |
| `name.json` | The JSON twin, compiled from the source for consumers that read plain JSON | No, generated |
| `name.md` | The document describing the policy | No, generated |
| `README.md` in each directory | The index of what the directory holds | Only outside the index markers |

A few older policies only have a `.json` file. For those the `.json` is the
source, until someone ports it to HJSON.

Changes made by hand to a generated file are lost the next time it is
generated, and CI rejects a pull request where a generated file does not match
its source.

### Regenerating

After changing a source, run this at the root of the repository:

```sh
make json docs
```

`make json` compiles the twins and `make docs` writes the documents and the
directory indexes. Only the files whose source changed are rebuilt. To rebuild
everything regardless, which is what CI does, run:

```sh
make -B json docs
```

Commit the regenerated files in the same pull request as the source.

Compiling resolves the policies a source references by fetching them from
GitHub, so it needs network access. That fetch fails now and then with an error
about cloning or checking out a commit; run the command again.

### Directory READMEs

The table between the `<!-- policyctl:index:...:begin -->` and `:end` markers
of a README is generated. Text outside the markers is preserved, so titles and
introductions can be written by hand.

## Writing a policy

- Put the policy in the directory of the technology or format it checks
  (`slsa/`, `openvex/`, `sbom/`...). Policy sets go under `sets/` and policy
  groups under `groups/`.
- Give it a stable `id` and, under `meta`, a `name` and a `description` saying
  what it checks and when it fails. The documentation is generated from them.
- A new directory needs an entry in the list in the root
  [README](README.md).

### Referencing other policies

Sets and groups reference the policies they are made of with a locator naming
this repository, a commit and the path of the file:

```
git+https://github.com/policylabs/policies@<full commit sha>#slsa/slsa-builder-id.json
```

- Use `policylabs/policies`, the home of this repository.
- Pin the reference to a full commit. The compiled twin embeds the policy as
  it was at that commit.
- The commit has to be on `main`, because the compiler fetches it from GitHub.
  A set or group built on policies that are new or changed therefore takes two
  pull requests: the first adds the policies, the second adds or updates the
  set, pinned to the commit the first one merged as.

A source that cannot compile yet, because what it references is not merged,
can be listed in `EXCLUDE` in the [`Makefile`](Makefile) so it is neither
compiled nor documented. Take it off the list as soon as it compiles.

## AMPEL versions

People run these policies with the AMPEL they have installed, and a policy
that uses something their version lacks does not fail a check: it does not
load, and takes down the set or group it is part of. So what is admitted
here works with every version of AMPEL that is supported.

**To be admitted, a policy, set or group must work with three versions of
AMPEL:**

| Version | What it is |
| --- | --- |
| **HEAD** | The AMPEL this repository builds against, pinned in [`go.mod`](go.mod). |
| **current** | The latest release. |
| **EOL** | The release before it, which is supported until the next one is out. |

"Works" means that it loads and that its tests give the same result on the
three. The tests run on all of them, in CI and with `go test ./...`.

This covers everything a policy can use: fields of the policy language,
functions and variables of the runtime, plugins, transformers and collectors.
Something AMPEL adds can be used here once the release it came out in is the
EOL one, which is at the release after it. A feature that ships in v1.6 is
admitted when v1.7 is released: from then the supported versions are v1.7
and v1.6, and both have it.

- Changes to policies already here follow the same rule: a fix cannot take
  a policy away from a version it worked with.
- A set or group is held to it through what it references. It cannot
  reference a policy under `preview/`.
- Do not work around the rule by skipping the tests of the older versions.

The rule holds from the day it was written. A few policies were admitted
before it with tests that skip the older versions, and they stay where they
are: nothing is moved out of the main tree. They are listed in
[`criteria_test.go`](criteria_test.go), and the list only gets shorter.

### What applications find: the indexes

Applications that search the policies read an index of the repository,
which a workflow builds and publishes at every push to main. There are two:

| Index | What is in it |
| --- | --- |
| `ghcr.io/policylabs/policies/index:latest` | The main tree: what every supported version of AMPEL evaluates |
| `ghcr.io/policylabs/policies/index:preview` | What is under `preview/`, for those on a newer AMPEL who ask for it |

A directory with a file named `.noindex` is in neither, nor are those under
it. It marks what is there for the sets and the groups to reference and not
for their users to find, as the groups of the OSPS Baseline, one a control,
that its set is assembled from. The file is empty. What it leaves out is
still compiled, documented and tested, and the materials that reference it
are indexed with the controls it checks. `make index` and
`make index-preview` print the two.

### The main tree two releases from now: `preview/`

`preview/` is the main tree as it is to be two AMPEL releases from now. What
AMPEL has at HEAD comes out in the next release and is on every supported
version at the one after it. Policies written for it today go under
`preview/`, and roll forward into the main tree when that day comes.

It is laid out as the repository is, and a file in it stands for the file at
the same path in the main tree: `preview/slsa/` for `slsa/`, `preview/sets/`
for `sets/`, `preview/groups/` for `groups/`. It holds two kinds of things:

- **New policies**, which will be added to the main tree.
- **The next version of a policy that is in the main tree**, at the same path
  and with the same `id`: the one that uses the new feature. It will replace
  the one in the main tree, which stays as it is until then.

A policy under `preview/`:

- MUST state the oldest AMPEL that evaluates it in `meta.min_ampel_version`,
  as `v1.6`. AMPEL from v1.6 on refuses it with a message saying which version
  it needs. Older versions do not know the field and fail to read the policy.
- Has tests like any other, each with the same version in `ampel-version`
  so that it is skipped where it cannot run. It must work on HEAD.
- Is documented like the rest, but its twin is not compiled: it is the
  source as JSON, with its references as they are written.
- References the policies of this repository from the tree, as
  `$/slsa/has-attestation.json`, and not at a commit. What it references
  does not have to be merged first.
- Comes with no promise: it can change or go away, and a reference to it
  should expect to be updated.

**Rolling forward.** When a release of AMPEL makes the version a preview
policy needs the EOL one, the policy takes its place in the main tree: it is
added there, or replaces the one at its path. It arrives as it is, with its
`id` and its `min_ampel_version`: the requirement it was written with is in
the main tree from then on, and gives anyone still on an older AMPEL an error
they can act on. Only its tests change, losing their `ampel-version` as they
now run on every supported version. References pinned to a commit keep
working, as they name the file as it was then.

## Testing

Policies are tested by evaluating them against attestation fixtures. Each
directory declares its tests in a `.ptests.yaml` file and the fixtures live
under [`testdata/`](testdata/):

```yaml
tests:
  - name: vexing-fails-when-vulns-not-vexed
    policy: project-is-vexing.json
    expect: FAIL
    subject: "sha256:7950b24d06407456038435a2a3dfd99531ae8e35940b6fc4dae3cd6f1b504585"
    attestations:
      - ../testdata/openvex/osv-with-vulns.intoto.json
```

Run them all with:

```sh
go test ./...
```

- A new policy comes with tests: at least one case that passes and one that
  fails.
- A fix comes with a test that fails without it.
- A test that names a `.json` policy runs the twin, so regenerate the twins
  before testing.
- The tests run on the three [versions of AMPEL](#ampel-versions) a policy
  must work with, and a case has to give the same result on all of them.
- Only a test of a policy under `preview/` states the first version it
  works with in `ampel-version`, which skips the case on older ones.

## What CI checks

Every pull request runs two jobs:

- **test** runs `go test ./...`: the tests of the policies, on the three
  [versions of AMPEL](#ampel-versions), and the checks of the rules on those
  versions. The checks fail when a test of the main tree skips a version,
  when something outside `preview/` references what is in it, and when
  something under `preview/` does not state its `min_ampel_version`, has a
  test without an `ampel-version` or references a file that is not in the
  tree.
- **Generated files are up to date** rebuilds every twin and document and
  fails when the result differs from what the pull request commits, or when a
  source does not compile. The failure message lists the files and the command
  that fixes them, which is almost always `make -B json docs` followed by
  committing the result.

## Pull requests

- Keep each pull request to one logical change.
- Sign off your commits with `git commit -s`, certifying the
  [Developer Certificate of Origin](https://developercertificate.org/).
- Say in the description what the policy checks or what the change fixes.

Contributions are licensed under the [Apache License 2.0](LICENSE).
