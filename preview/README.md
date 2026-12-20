# Preview Policies

The main tree of this repository as it is to be two AMPEL releases from now.

Everything outside this directory works with every supported version of
AMPEL: the one the repository builds against, the latest release and the
release before it. What AMPEL has today in development comes out in its next
release and is on every supported version at the one after it. Policies
written for it go here in the meantime, and roll forward into the main tree
when that day comes.

A file here stands for the file at the same path in the main tree. It is
either a new policy, or the next version of the one that is there now: same
path, same `id`, using what the newer AMPEL adds.

## Before using one

- **Check the version it needs.** Each policy states it in
  `meta.min_ampel_version`. AMPEL v1.6 and later refuse a policy that asks
  for a later version, with an error naming both. Older versions do not know
  the field and fail to read the policy at all.
- **Expect change.** A preview policy comes with no promise: it can change or
  be removed. Pin references to a commit, as with any other policy, and
  expect to update them.
- **It will roll forward.** Once every supported version of AMPEL can
  evaluate a policy, it takes its place in the main tree as it is here: with
  the same `id` and the same `min_ampel_version`. If the main tree has a
  policy at that path, this one replaces it. A reference pinned to a commit
  keeps working.

## Rules for what goes here

1. The directory is laid out as the repository is, and a policy goes at the
   path it will have in the main tree: `preview/slsa/` for `slsa/`,
   `preview/sets/` for `sets/`, `preview/groups/` for `groups/`. The next
   version of a policy of the main tree keeps its file name and its `id`.
2. Every policy, set and group MUST state the oldest AMPEL that can evaluate
   it in `meta.min_ampel_version`, as `v1.6`:

   ```hjson
   {
       id: example-policy
       meta: {
           name: Example policy
           description: What it checks and when it fails.
           min_ampel_version: v1.6
       }
   }
   ```

   The requirement rolls forward with the policy: it is in the main tree
   once the policy is.

3. It has tests like any other policy, and every test case states the same
   version in `ampel-version`, so the case is skipped on the versions that
   cannot run it. The tests must pass on the AMPEL the repository builds
   against.
4. Nothing outside this directory references what is in it.
5. What it references of this repository, it references from the tree, as
   `$/slsa/has-attestation.json`, and not at a commit. Its JSON twin keeps
   the references: the policies are not assembled into it, as they are in
   the twins of the main tree.

CI checks them. See [AMPEL versions](../CONTRIBUTING.md#ampel-versions)
in the contributing guide for the whole policy and for when a preview policy
is promoted.
