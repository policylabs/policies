# Standardized Dependency Tooling

All build and release pipelines MUST use standardized tooling where available to ingest dependencies at build time.

Checked through the release SBOM with the `sbom/sbom-contains-lockfile` policy, which looks for a language dependency lockfile among the project's files.

This is the group for an artifact. Its evidence is about the commit the artifact was built from, so the group first gets from the artifact to that commit: through the artifact's [SLSA build provenance](https://slsa.dev/spec/v1.2/build-provenance), which names the commit among what the build resolved. When the artifact has no build provenance, it reads the commit from its SBOM instead, as the reference to the revision of the component the SBOM describes. The SBOM is read through protobom, so one in SPDX 2, SPDX 3 or CycloneDX is followed alike.

## Overview

| Property | Value |
|----------|-------|
| **Type** | PolicyGroup |
| **ID** | `OSPS-BR-05` |
| **Blocks** | 1 |
| **Enforce** | ON |

## Structure

```mermaid
flowchart TD
    G["📂 OSPS-BR-05"]
    G --> G_B0["⚡ Block 1"]
    G_B0 --> G_B0_P0["🛡️ Dependency Lockfile in SBOM"]
```

## Block: `block-1` (assert: AND)

### Dependency Lockfile in SBOM

Checks that the project keeps a **dependency lockfile** under version control, by looking for one among the files listed in its SBOM.

A lockfile is what the dependency tooling of a language writes to fix the versions a build takes. A file counts when its name is one of:

- **Go**: `go.mod`, `go.sum`
- **Python**: `requirements.txt`, `poetry.lock`, `Pipfile.lock`, `uv.lock`, `pdm.lock`, `pylock.toml`
- **JavaScript**: `package-lock.json`, `npm-shrinkwrap.json`, `yarn.lock`, `pnpm-lock.yaml`, `bun.lock`, `bun.lockb`, `deno.lock`
- **Ruby**: `Gemfile.lock`, `gems.locked`
- **Rust**: `Cargo.lock`
- **PHP**: `composer.lock`
- **Java and Kotlin**: `gradle.lockfile`
- **.NET**: `packages.lock.json`
- **Swift and Objective-C**: `Package.resolved`, `Podfile.lock`
- **Dart**: `pubspec.lock`
- **Elixir**: `mix.lock`
- **Haskell**: `cabal.project.freeze`, `stack.yaml.lock`
- **Nix**: `flake.lock`
- **Bazel**: `MODULE.bazel.lock`
- **C and C++**: `conan.lock`
- **Terraform and OpenTofu**: `.terraform.lock.hcl`
- **Helm**: `Chart.lock`

The file can be in any directory of the project: it is matched by its name, whatever the path before it, and upper and lower case are told apart.

The policy fails when the SBOM lists none of them, also when the SBOM does not list the files of the project at all: it needs an SBOM of the source code, with its files.

#### Overview

| Property | Value |
|----------|-------|
| **Type** | Policy |
| **ID** | `sbom-contains-lockfile` |
| **Assert mode** | AND |
| **Tenets** | 1 |
| **Enforce** | ON |

#### Tenets

##### Tenet: `01-lockfile`

**Attestation types:**
- `https://spdx.dev/Document`
- `https://spdx.dev/Document/v3`
- `https://cyclonedx.org/bom`

**Evaluation:**
```cel
size(outputs["files"]) > 0
```

**Outputs:**
- `files`: `sboms[0].get_node_list().get_nodes().filter(n, ['go.mod', 'go.sum', 'requirem...`

**On pass:** Found a package lock file

**On fail:** Could not detect a package lock file
**Guidance:** Handle the project's dependencies with the tooling of its language and commit the lockfile it writes, for example go.sum, package-lock.json, poetry.lock, Cargo.lock or Gemfile.lock (the policy's description lists every name it recognizes). If the lockfile is in the repository, check that the SBOM lists the project's files.


