#!/bin/sh
# Tags $CI_COMMIT_SHA with the next patch version and pushes the tag, if
# something that ends up in the package changed since the last tag; the tag
# pipeline then releases it. Exits 2 instead if a commit since the last tag is
# feat or breaking. Used by the release-train and security-gate jobs.
# Needs $RELEASE_TOKEN (project access token, write_repository): CI_JOB_TOKEN
# cannot push tags.
set -eu

: "${CI_COMMIT_SHA:?}" "${RELEASE_TOKEN:?}"

last="$(git describe --tags --abbrev=0 --match 'v[0-9]*' "$CI_COMMIT_SHA")"
echo "$last" | grep -Eq '^v[0-9]+\.[0-9]+\.[0-9]+$' || { echo "unexpected last tag ${last}" >&2; exit 1; }

if git diff --quiet "$last" "$CI_COMMIT_SHA" -- . \
    ':!*.md' ':!*_test.go' ':!.gitlab-ci.yml' ':!.golangci.yml' ':!.grype.yaml' \
    ':!renovate.json' ':!upload-deb.yaml' ':!tools/'; then
    echo "nothing to release since ${last}"
    exit 0
fi

range="${last}..${CI_COMMIT_SHA}"

# Minor and major are a human decision (Conventional Commits): exit 2 makes the
# job orange until someone tags vX.Y.0 or vX.0.0 by hand.
bump=""
if git log --no-merges --format=%s "$range" | grep -Eq '^[a-z]+(\([^)]*\))?!:' ||
    git log --no-merges --format=%b "$range" | grep -Eq '^BREAKING[ -]CHANGE:'; then
    bump=major
elif git log --no-merges --format=%s "$range" | grep -Eq '^feat(\([^)]*\))?:'; then
    bump=minor
fi
if [ -n "$bump" ]; then
    echo "${bump} change since ${last}, not tagging a patch; tag the ${bump} release by hand:" >&2
    git log --oneline --no-merges "$range" >&2
    exit 2
fi

next="${last%.*}.$((${last##*.} + 1))"
echo "Tag ${next} (changes since ${last}):"
git log --oneline --no-merges "$range"
git -c user.name="release-train" -c user.email="release-train@noreply.${CI_SERVER_HOST}" \
    tag -a "$next" -m "release $next" "$CI_COMMIT_SHA"
git push "https://release-train:${RELEASE_TOKEN}@${CI_SERVER_HOST}/${CI_PROJECT_PATH}.git" "refs/tags/${next}"
