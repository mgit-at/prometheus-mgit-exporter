#!/usr/bin/env bash
# Version comes from the git tag vX.Y.Z; Bazel runs this on every build (.bazelrc).
# Untagged commits get e.g. 1.11.5~3~g<sha> so they never look like a release.
set -euo pipefail

if version="$(git describe --tags --match 'v[0-9]*' --dirty 2> /dev/null)"; then
    version="${version#v}"
else
    version="0.0.0-$(git rev-parse --short=12 HEAD)"
fi

echo "STABLE_DEB_VERSION ${version//-/\~}"
