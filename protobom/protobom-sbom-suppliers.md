# Component Suppliers

Checks that the SBOM names the **supplier** of the software it describes and of each of its direct dependencies: the entity that creates, defines and identifies the component.

**Fails** when any of them has no supplier, or when the SBOM describes no software. The components at fault are listed in the `missing` output.

Only packages are looked at, not files.

The SBOM is read through [protobom](https://github.com/protobom/protobom), so SPDX and CycloneDX documents are handled alike.

## Overview

| Property | Value |
|----------|-------|
| **Type** | Policy |
| **ID** | `PROTOBOM-SUPPLIERS` |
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
    P["🛡️ Component Suppliers"]
    inputs --> P
    P --> P_T0["📋 tenet-1"]
```

## Tenets

### Tenet: `tenet-1`

**Evaluation:**
```cel
size(outputs.missing) > 0 && outputs.missing.all(l, size(l) == 0)
```

**Outputs:**
- `missing`: `size(sboms) > 0 ? sboms[0].get_node_list().get_root_nodes().map(r, sboms[0].g...`

**On pass:** The software described and its direct dependencies name their supplier

**On fail:** Components of the SBOM name no supplier
**Guidance:** Record the supplier of each component listed in the `missing` output: the `supplier` of an SPDX package or of a CycloneDX component.

