# sets/ntia-minimum-elements

The NTIA Minimum Elements for a Software Bill of Materials (2021) as an AMPEL
policy set. It checks the report's data fields, the SBOM's format and its
depth, each by the framework-agnostic policy under
[`protobom/`](../../protobom/) that does the check, with the control it
answers laid over it.

## Policy sets

<!-- policyctl:index:sets:begin -->
| ID | Name | Version | Policies | Groups | Predicate types |
|----|------|---------|----------|--------|-----------------|
| [`NIST-SBOM-ME`](policy.md) | NTIA Minimum Elements for an SBOM | 4 | 11 | 0 | `https://cyclonedx.org/bom`<br>`https://spdx.dev/Document`<br>`https://spdx.dev/Document/v3` |
<!-- policyctl:index:sets:end -->
