# harness/mk/release.mk — Binaries des Release (SPEC-218 Nr. 5 d). Kein Gate: keine Zeile an GATE_CHECKS (ADR-0035); der Workflow `release`
# ruft das Ziel. Der Bau ist netzlos außer der Stufe deps; geschrieben wird allein nach RELEASE_DIR.
DOCKER ?= docker
VERSION ?= dev
DOCKER_BUILD ?= $(DOCKER) build --progress=plain
RELEASE_DIR ?= release-binaries

.PHONY: release-binaries

release-binaries: ## Binaries odata-recorder-<os>-<arch> (linux, darwin; amd64, arm64) und SHA256SUMS nach RELEASE_DIR (Dockerfile, Stufe binaries; SPEC-218) — KEIN Gate
	$(DOCKER_BUILD) --target binaries --build-arg VERSION=$(VERSION) --output type=local,dest=$(RELEASE_DIR) .
	cd $(RELEASE_DIR) && sha256sum odata-recorder-linux-amd64 odata-recorder-linux-arm64 odata-recorder-darwin-amd64 odata-recorder-darwin-arm64 > SHA256SUMS
