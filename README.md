# ocm-fleet-extension-hypershell

OpenShell gateway fleet management extension for
[OCM Fleet](https://github.com/stolostron/ocm-fleet) — provisioned through
Fleet's addon contracts. Reorganizes
[HyperShell](https://github.com/openshift-online/hypershell) around Fleet as a
first-class extension: Fleet owns shared platform responsibilities (APIs,
authorization, persistence, placement, orchestration, delivery); this
extension owns OpenShell-specific behavior.

Experimental. See `docs/fleet-integration.md` for the current integration
model and known platform gaps.
