# Preview Policies

Policies, policy sets and policy groups that need a version of AMPEL newer
than the ones the rest of this repository works with.

Everything outside this directory works with every supported version of
AMPEL: the one the repository builds against, the latest release and the
release before it. What is here uses something that at least one of them does
not have yet. It is where a new feature of AMPEL gets policies and tests
before it can be relied on.

## Before using one

- **Check the version it needs.** Each policy states it in
  `meta.min_ampel_version`. AMPEL v1.6 and later refuse a policy that asks
  for a later version, with an error naming both. Older versions do not know
  the field and fail to read the policy at all.
- **Expect change.** A preview policy comes with no promise: it can change or
  be removed. Pin references to a commit, as with any other policy, and
  expect to update them.
- **It will move.** Once every supported version of AMPEL can evaluate a
  policy it moves to its directory in the main tree, with the same `id`. A
  reference pinned to a commit keeps working after the move.

## Rules for what goes here

1. The directory is laid out as the repository is: a policy that will live
   in `slsa/` goes in `preview/slsa/`, a set in `preview/sets/`, a group in
   `preview/groups/`.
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

3. It has tests like any other policy, and every test case states the same
   version in `ampel-version`, so the case is skipped on the versions that
   cannot run it. The tests must pass on the AMPEL the repository builds
   against.
4. Nothing outside this directory references what is in it.

CI checks the four. See [AMPEL versions](../CONTRIBUTING.md#ampel-versions)
in the contributing guide for the whole policy and for when a preview policy
is promoted.
