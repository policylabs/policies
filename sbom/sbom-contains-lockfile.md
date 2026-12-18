# Dependency Lockfile in SBOM

Looks through the files listed in the project's SBOM for a language dependency lockfile, such as those of Go, Python, npm or Ruby tooling, in any directory of the project, and fails when none is found.

## Overview

| Property | Value |
|----------|-------|
| **Type** | Policy |
| **ID** | `sbom-contains-lockfile` |
| **Assert mode** | AND |
| **Tenets** | 1 |
| **Enforce** | ON |

## Structure

```mermaid
flowchart TD
    subgraph inputs["Inputs"]
        A0["📄 https://cyclonedx.org/bom"]
        A1["📄 https://spdx.dev/Document"]
        A2["📄 https://spdx.dev/Document/v3"]
    end
    P["🛡️ Dependency Lockfile in SBOM"]
    inputs --> P
    P --> P_T0["📋 01-lockfile<br/>spdx.dev/Document, spdx.dev/Document/v3, cyclonedx.org/bom"]
```

## Tenets

### Tenet: `01-lockfile`

**Attestation types:**
- `https://spdx.dev/Document`
- `https://spdx.dev/Document/v3`
- `https://cyclonedx.org/bom`

**Evaluation:**
```cel
size(outputs["files"]) > 0
```

**Outputs:**
- `files`: `sboms[0].get_node_list().get_nodes().filter(n, ['requirements.txt', 'poetry.l...`

**On pass:** Found a package lock file

**On fail:** Could not detect a package lock file
**Guidance:** Ensure your project uses Go, Python, npm or RubyGems tooling to handle its dependencies, and that the file it writes (go.mod, go.sum, requirements.txt, poetry.lock, package-lock.json or Gemfile.lock) is in the repository

