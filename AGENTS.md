# Rules for Agents

This is the HyperShell extension for OCM Fleet: an OpenShell gateway
fleet-management extension that reorganizes
[openshift-online/hypershell](https://github.com/openshift-online/hypershell)
around [OCM Fleet](https://github.com/stolostron/ocm-fleet). It is a Go
module consumed by Fleet's composition edge; it never imports Fleet code,
and Fleet never reaches into this module's internals.

## Layout

- `api/` - the public, Fleet-agnostic surface: addon identity and
  capabilities, the OpenShell Gateway extension-resource schema (embedded
  proto), and the managed-resource manifest wire shapes. Changes to the
  proto or the envelope shape are wire contracts: bump and coordinate.
- `agent/` - the delivery behavior: namespace plus Helm release
  reconciliation for one gateway on one target cluster.
- `pin/` - the pinned OpenShell release coordinates
  (`pin/OPENSHELL_VERSION`) and their parsed form.
- `chart.go` - the module-root package embedding the vendored chart and
  materializing it to a directory for the helm CLI
  (`hypershell.MaterializeChart`).
- `charts/openshell/` - the vendored upstream OpenShell chart, replaced
  wholesale by `make vendor-openshell-chart`. Do not hand-edit; local
  patches are a deliberate follow-up, not the current model.

## Conventions

- Follow test-driven development: write failing tests first, then the
  code that makes them pass.
- Both delivery operations are idempotent by contract (at-least-once
  semantics from the platform). Never add one-shot state.
- Image references are always fully qualified and explicitly pinned (tag
  or digest); floating references are validation errors.
- The provisioner shells out to the `helm` CLI rather than the Helm SDK,
  to keep the dependency graph compatible with Kubernetes client
  libraries. Keep it that way unless a forced upgrade makes it untenable.
- Errors are explicit, contextual, and never carry secret material.
- Keep Kubernetes client library versions aligned with the versions used
  by the consuming OCM Fleet server module (see `server/go.mod` there) to
  avoid dependency conflicts at composition time.

## Verification

Run `make check` (build, vet, test) before considering work done. The
unit suite covers spec decoding, values building, namespace
reconciliation, and Helm release reconciliation against fakes; it needs
neither a cluster nor the `helm` binary.
