// Package api exposes the extension's public, Fleet-agnostic surface: the
// addon identity and capabilities, the OpenShell Gateway extension
// resource schema, and the managed-resource manifest wire shapes. OCM
// Fleet composes this extension at its bootstrap edge by mapping these
// plain values onto the platform's internal addon contracts. This package
// must never import Fleet code: the dependency direction is Fleet imports
// the extension, never the reverse.
package api

import (
	_ "embed"
)

const (
	// AddonID identifies the extension to the platform. Per the
	// platform's addon-ownership rule it is also the required prefix of
	// every resource type the extension owns.
	AddonID = "hypershell.open-cluster-management.io"

	// AddonName is the human-readable addon name.
	AddonName = "HyperShell OpenShell Gateway Provider"

	// TargetType is the delivery target type this extension's agent
	// serves.
	TargetType = "hypershell"

	// SelfTargetID is the fixed target a Gateway managed resource's
	// derived fulfillment is routed to (registered self-target
	// relation).
	SelfTargetID = "hypershell-local"

	// GatewayResourceType is the managed resource type for OpenShell
	// gateways.
	GatewayResourceType = AddonID + "/Gateway"

	// GatewayCollectionID is the collection identifier gateways are
	// addressed under (gateways/{id}).
	GatewayCollectionID = "gateways"

	// ProtoPackage is the proto package of the embedded spec schema.
	ProtoPackage = "ocm.hypershell.v1alpha"

	// ProtoVersion is the API version of the embedded spec schema.
	ProtoVersion = "v1alpha"

	// SpecMessage is the fully-qualified spec message of the gateway
	// schema.
	SpecMessage = ProtoPackage + ".OpenShellGatewaySpec"

	specProtoPath = "ocm/hypershell/v1alpha/openshell_gateway_spec.proto"

	// GatewayManifestType is the manifest type of a bare
	// OpenShellGatewaySpec payload (an inline manifest on a deployment,
	// no envelope).
	GatewayManifestType = "api.hypershell.gateway"

	// ManagedGatewayManifestType is the manifest type of a
	// managed-resource spec envelope carrying an OpenShellGatewaySpec.
	// It is the manifest type the gateway schema's fulfillment relation
	// declares.
	ManagedGatewayManifestType = "managed.api.hypershell.gateway"
)

//go:embed openshell_gateway_spec.proto
var gatewaySpecProto string

// Manifest is one delivery manifest in the extension's own wire form.
// The composition shim maps the platform's manifests onto this shape;
// Type selects how Raw is interpreted.
type Manifest struct {
	Type string
	Raw  []byte
}

// Addon describes the extension's identity and declared capabilities in
// declarative form. The composition shim maps it onto the platform's
// addon descriptor.
type Addon struct {
	ID   string
	Name string
	// TargetType is the target type of the delivery capability.
	TargetType string
	// ManagedResourceTypes are the extension resource types with a
	// management capability.
	ManagedResourceTypes []string
}

// Descriptor returns the extension's declarative descriptor data.
func Descriptor() Addon {
	return Addon{
		ID:                   AddonID,
		Name:                 AddonName,
		TargetType:           TargetType,
		ManagedResourceTypes: []string{GatewayResourceType},
	}
}

// ExtensionSchema carries everything the platform needs to compile and
// serve the dynamic extension-resource API for the gateway type, plus the
// self-target fulfillment relation that routes derived fulfillments to
// this extension's agent.
type ExtensionSchema struct {
	// ResourceType is the managed resource type (also the addon-owned
	// type identity).
	ResourceType string
	// ProtoPackage, Version, CollectionID, Singular, and Plural define
	// the dynamic API surface.
	ProtoPackage string
	Version      string
	CollectionID string
	Singular     string
	Plural       string
	// ProtoFiles maps import paths to inline proto source; EntryFile is
	// where compilation starts.
	ProtoFiles map[string]string
	EntryFile  string
	// SpecMessage is the fully-qualified spec message.
	SpecMessage string
	// SelfTargetID routes derived fulfillments to the extension's own
	// agent via the registered self-target relation.
	SelfTargetID string
	// ManifestType is the manifest type the derived fulfillment
	// produces.
	ManifestType string
}

// GatewaySchema returns the OpenShell Gateway extension resource schema,
// with the spec proto embedded as inline source for the platform's
// dynamic compiler.
func GatewaySchema() ExtensionSchema {
	return ExtensionSchema{
		ResourceType: GatewayResourceType,
		ProtoPackage: ProtoPackage,
		Version:      ProtoVersion,
		CollectionID: GatewayCollectionID,
		Singular:     "Gateway",
		Plural:       "Gateways",
		ProtoFiles:   map[string]string{specProtoPath: gatewaySpecProto},
		EntryFile:    specProtoPath,
		SpecMessage:  SpecMessage,
		SelfTargetID: SelfTargetID,
		ManifestType: ManagedGatewayManifestType,
	}
}
