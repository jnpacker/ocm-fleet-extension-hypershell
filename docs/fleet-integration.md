# Fleet integration model

This document is the contract between this extension and OCM Fleet. It
covers how the extension is composed today, why that composition is
transitional, and which platform gaps must close for the model to become
permanent.

## Principle: the dependency direction is one-way

Fleet owns shared platform responsibilities: APIs, authorization,
persistence, placement, orchestration, and delivery. This extension owns
OpenShell-specific behavior: what a gateway is, and how one is
provisioned onto a cluster.

That split is enforced in code. This module exposes plain data and
interfaces (`api.Addon`, `api.ExtensionSchema`, `agent.Provisioner`) and
imports no Fleet packages. The Fleet server imports this module and maps
those values onto its internal addon contracts at its composition edge
(`server/internal/bootstrap`). If a change seems to require importing
Fleet code from here, that is a signal the platform contract is missing a
surface - file that as a platform gap rather than working around it.

## What the extension provides

| Surface | Source | Fleet mapping |
| --- | --- | --- |
| Addon identity and capabilities | `api.Descriptor()` | `domain.AddonDescriptor` with a delivery capability for target type `hypershell` and a managed-resource capability for `hypershell.open-cluster-management.io/Gateway` |
| Gateway extension-resource schema | `api.GatewaySchema()` | `domain.ExtensionResourceSchema`: proto package `ocm.hypershell.v1alpha`, collection `gateways`, inline proto source compiled by the dynamic schema activator, management section with a registered self-target relation |
| Delivery behavior | `agent.HelmProvisioner` (`Deliver`/`RemoveDelivery`) | `domain.DeliveryAgent` adapter in the composition shim |

The gateway managed resource routes to the extension's own fixed target
(`hypershell-local`) via the registered self-target relation, producing
manifests of type `managed.api.hypershell.gateway` - the managed-resource
spec envelope `{"name", "uid", "spec"}` that `api.UnwrapManagedGateway`
decodes. This mirrors the Kind addon's cluster pattern and the V1
single-target shape the AWS OpenShift provisioning plan recommends.

## Provisioning scope (current slice)

A converged gateway is a namespace (`openshell-<16 hex>`, derived from the
resource UID) plus a Helm release of the vendored upstream OpenShell
chart at the pinned release, with every image set explicitly and the
gateway workload kept off BestEffort. Release reconciliation follows
HyperShell's discipline: absent -> install; deployed or failed -> upgrade
`--reset-values`; pending-* -> uninstall then install (helm refuses new
operations on a pending release).

Deliberately out of scope for this slice, tracked as follow-ups:

- External database wiring (the chart's SQLite backend is used)
- Keycloak/OIDC client provisioning and routing (Gateway API routes,
  cert-manager integration)
- Per-gateway console deployment
- Inventory reporting and observed-state fields
- Credential-plane (Vault) integration
- Multi-target placement (the self-target relation is single-fixed-target)

Target-cluster prerequisite: the chart's agent-sandbox preflight requires
the [Agent Sandbox](https://github.com/kubernetes-sigs/agent-sandbox) CRDs
(`agents.x-k8s.io`) to be served by the target cluster, or install fails.
The preflight is a real provision-time gate; the chart's
`agentSandbox.preflight.enabled=false` escape hatch exists for offline
rendering only and the provisioner never sets it.

## Why the composition is transitional

Fleet today composes production addons in-process at bootstrap; there is
no server-side implementation of the fleetlet service protocol, no
external addon enable/connect channel, and no published Fleet SDK. The
AWS OpenShift provisioning plan (see the OCM Fleet repository,
`docs/design/addons/aws-openshift-provisioning.md`) records the same gaps.

Until those land:

- The Fleet-side wiring is a small, clearly marked, env-gated shim in
  `server/internal/bootstrap` that imports this module and adapts it to
  the internal contracts. It exists to prove the end-to-end pattern; it
  is removed when the external addon runtime lands.
- The extension's kubeconfig for the local target is supplied by the
  shim from configuration (in-cluster config or an explicit kubeconfig),
  not by a platform credential surface.

## Platform gaps this extension files, not works around

These belong to Fleet, and closing them is what makes the composition
permanent:

1. **No public Fleet addon SDK/protocol.** The contracts
   (`AddonDescriptor`, `ExtensionResourceSchema`, `DeliveryAgent`) live
   under `server/internal` and cannot be imported externally. They need a
   versioned public surface.
2. **No external addon runtime.** Enable/Connect happen in-process at
   startup; a separate addon cannot register dynamically.
3. **No server-side fleetlet.** Remote addon delivery over a fleetlet
   channel is specified but unimplemented.
4. **Delivery authentication is incomplete for external agents.** The
   wire `DeliveryAuth` carries claims, not a bearer token, and the
   authenticated `PausedAuth` request path needs an explicit external
   protocol.

Each of these is generic platform work, not OpenShell-specific work.
