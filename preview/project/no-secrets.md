# No Secrets in the Repository

Checks that **the repository of the project holds no file that is known to keep secrets**: private keys, credentials, tokens and the like.

The policy belongs to those about a project: it states one fact and is to read it from every document that can tell. For now there is one, the SBOM. A scan of the repository for secrets is the next.

## The SBOM

The SBOM of a repository lists its files. The policy reads them through [protobom](https://github.com/protobom/protobom), so SPDX 2, SPDX 3 and CycloneDX documents are handled alike, and fails when a file is named as those that keep secrets are:

| Kind | Names |
|---|---|
| Environment files | `.env` and `.env.*`, as `.env.local` or `.env.production`. Not the examples: `.env.example`, `.env.sample`, `.env.template`, `.env.dist`, `.env.defaults` |
| SSH private keys | `id_rsa`, `id_dsa`, `id_ecdsa`, `id_ed25519` |
| Keys and key stores | `*.key`, `*.p12`, `*.pfx`, `*.jks`, `*.keystore`, `*.ppk`, `*.kdbx` |
| Credentials of tools | `.pypirc`, `.netrc`, `.git-credentials`, `.htpasswd`, `.dockercfg`, `.docker/config.json`, `.aws/credentials`, `kubeconfig`, `.kube/config` |
| Credentials of services | `credentials.json`, `client_secret*.json`, `service-account*.json`, `secret.yaml`, `secrets.yaml` and the same in JSON and TOML |
| Terraform state | `*.tfstate`, `*.tfstate.backup` |

The names are matched in any directory and in any case.

**The files are not read.** The policy tells from the name alone, so it finds the file that was committed by mistake and not the token pasted into a source file. A file named so that holds no secret fails it too: a key used as a test fixture, for example. The context value `ignore` takes those out.

The SBOM has to list files. One that lists none says nothing about the repository, and fails.

## Overview

| Property | Value |
|----------|-------|
| **Type** | Policy |
| **ID** | `project-no-secrets` |
| **Assert mode** | AND |
| **Tenets** | 1 |
| **Enforce** | ON |

## Context Values

| Name | Type | Required | Default |
|------|------|----------|---------|
| `ignore` | string | no | `` |

## Structure

```mermaid
flowchart TD
    subgraph inputs["Inputs"]
        A0["📄 https://cyclonedx.org/bom"]
        A1["📄 https://spdx.dev/Document"]
        A2["📄 https://spdx.dev/Document/v3"]
        C0["⚙️ ignore: string = #quot;#quot;"]
    end
    P["🛡️ No Secrets in the Repository"]
    inputs --> P
    P --> P_T0["📋 01-sbom"]
```

## Tenets

### Tenet: `01-sbom`

**Evaluation:**
```cel
outputs.files > 0 && size(outputs.secrets) == 0
```

**Outputs:**
- `files`: `size(sboms.map(s, s.get_node_list().get_nodes().filter(n, string(n.type) == '...`
- `secrets`: `sboms.map(s, s.get_node_list().get_nodes().filter(n, string(n.type) == 'FILE'...`

**On pass:** The SBOM lists the files of the repository, and none is named as the files that keep secrets are.

**On fail:** The SBOM lists a file named as those that keep secrets are, or it lists no files.
**Guidance:** Take the file out of the repository and its history, and replace the secret it held: once pushed, it is to be taken as disclosed. Add the name to .gitignore. If the file holds no secret, name its path in the ignore context value. If the SBOM lists no files, generate it from the repository.

