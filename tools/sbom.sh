#!/usr/bin/env bash
# Generates SBOM from the bazel binary.
# The version is the release tag vX.Y.Z; other pipelines use "master".
set -euo pipefail

TOOL="prometheus-mgit-exporter"
TARGET="//:prometheus-mgit-exporter"
CDX_VERSION="${CDX_VERSION:-v1.12.0}"

VERSION="${CI_COMMIT_TAG:-master}"

GOROOT="$(bazel run @rules_go//go -- env GOROOT 2>/dev/null)"
export PATH="${GOROOT}/bin:${PATH}"
go install "github.com/CycloneDX/cyclonedx-gomod/cmd/cyclonedx-gomod@${CDX_VERSION}"
export PATH="$PATH:$(go env GOPATH)/bin"

bazel build "$TARGET"
bin="$(bazel info execution_root 2>/dev/null)/$(bazel cquery --output=files "$TARGET" 2>/dev/null)"

mkdir -p sbom
cyclonedx-gomod bin -json -licenses -assert-licenses -std -version "$VERSION" -output "sbom/${TOOL}.cdx.json" "$bin"
