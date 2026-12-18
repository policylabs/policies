# OpenEoX Data Available

Checks that the project **says when support for the artifact ends**, by looking for an attested [OpenEoX](https://openeox.org) document about it.

OpenEoX is the OASIS format for the end of life and end of security support dates of a product. The policy only looks for the attestation: the dates in it are not read, and a product whose support has ended passes as one that is supported does. Policies that read the dates can build on it.

## Overview

| Property | Value |
|----------|-------|
| **Type** | Policy |
| **ID** | `OPENEOX-EXISTS` |
| **Assert mode** | AND |
| **Tenets** | 1 |
| **Enforce** | ON |

## Structure

```mermaid
flowchart TD
    subgraph inputs["Inputs"]
        A0["📄 https://docs.oasis-open.org/openeox/core/v1.0"]
        A1["📄 https://docs.oasis-open.org/openeox/eox-core/v1.0"]
    end
    P["🛡️ OpenEoX Data Available"]
    inputs --> P
    P --> P_T0["📋 01-openeox<br/>docs.oasis-open.org/openeox/core/v1.0, docs.oasis-open.org/openeox/eox-core/v1.0"]
```

## Tenets

### Tenet: `01-openeox`

**Attestation types:**
- `https://docs.oasis-open.org/openeox/core/v1.0`
- `https://docs.oasis-open.org/openeox/eox-core/v1.0`

**Evaluation:**
```cel
size(predicates) > 0
```

**On pass:** Found an attested OpenEoX document about the artifact.

**On fail:** No attested OpenEoX document about the artifact was found.
**Guidance:** Write the end of life and end of security support dates of the project in an OpenEoX document and publish it in an attestation.

