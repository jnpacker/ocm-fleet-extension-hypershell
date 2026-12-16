OPENSHELL_VERSION_FILE := pin/OPENSHELL_VERSION
OPENSHELL_TAG ?= $(shell sed -n 's/^OPENSHELL_TAG=//p' $(OPENSHELL_VERSION_FILE))
OPENSHELL_CHART_REPO ?= $(shell sed -n 's/^OPENSHELL_CHART_REPO=//p' $(OPENSHELL_VERSION_FILE))
CHART_DIR := charts/openshell

.PHONY: build test vet check
build:
	go build ./...

vet:
	go vet ./...

test:
	go test ./...

check: build vet test

# Re-vendor the pinned OpenShell chart. Replaces charts/openshell wholesale
# with the upstream chart at OPENSHELL_TAG; commit the result so the
# extension always renders the exact pinned chart without network access
# at provision time.
.PHONY: vendor-openshell-chart
vendor-openshell-chart:
	rm -rf $(CHART_DIR) /tmp/openshell-vendor
	git clone --depth 1 --branch $(OPENSHELL_TAG) $(OPENSHELL_CHART_REPO) /tmp/openshell-vendor
	cp -r /tmp/openshell-vendor/deploy/helm/openshell $(CHART_DIR)
	rm -rf /tmp/openshell-vendor
	@echo "Vendored chart for $(OPENSHELL_TAG) into $(CHART_DIR)"
