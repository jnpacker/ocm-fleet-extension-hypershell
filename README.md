# ocm-fleet-extension-hypershell

OpenShell gateway fleet management extension for
[OCM Fleet](https://github.com/stolostron/ocm-fleet). It reorganizes
[HyperShell](https://github.com/openshift-online/hypershell) around Fleet
as a first-class extension: Fleet owns shared platform responsibilities
(APIs, authorization, persistence, placement, orchestration, delivery);
this extension owns OpenShell-specific behavior - what a gateway is, and
how one is provisioned onto a cluster.

One extension, two experiences (both preserved from HyperShell):

1. **Fleet-wide gateway management** - provision, place, upgrade, observe,
   and decommission OpenShell gateways across registered clusters through
   Fleet APIs and UI.
2. **Per-gateway OpenShell management** - users connect to a gateway's
   OpenShell console or CLI to manage workspaces, providers, and
   sandboxes inside that gateway. OpenShell remains the system of record
   inside the gateway.

Experimental. See [docs/fleet-integration.md](docs/fleet-integration.md)
for the composition model and the platform gaps that gate the permanent
integration.

## What this module contains

- `api/` - the public, Fleet-agnostic surface: addon identity and
  capabilities, the OpenShell Gateway extension-resource schema (embedded
  proto), and the managed-resource manifest wire shapes.
- `agent/` - the delivery behavior: deterministic namespace
  (`openshell-<16 hex>`) plus Helm release reconciliation of the vendored
  upstream OpenShell chart, idempotent under replay.
- `pin/` - the pinned OpenShell release coordinates
  (`pin/OPENSHELL_VERSION`).
- `charts/openshell/` - the vendored upstream chart at the pinned release
  (`make vendor-openshell-chart` re-vendors it).

## Development

```shell
make check                # build, vet, test
make vendor-openshell-chart  # re-vendor the pinned upstream chart
```

The unit suite needs neither a cluster nor the `helm` binary; release
reconciliation is tested against fakes.

Bumping the pinned release: update `pin/OPENSHELL_VERSION`, run
`make vendor-openshell-chart`, and commit both together so the chart and
image pins always agree.
