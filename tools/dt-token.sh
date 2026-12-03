#!/bin/sh
# Exchanges the GitLab ID token ($DT_ID_TOKEN, see id_tokens in .gitlab-ci.yml)
# for a Dependency-Track session of the given service account and prints it.
# Usage: tools/dt-token.sh <service-account>
set -eu

: "${1:?service account missing}" "${DT_ID_TOKEN:?}"

# token via stdin so it never shows up in the process list
response="$(printf '%s' "$DT_ID_TOKEN" | curl --silent --show-error --fail \
    -X POST "https://deps.mgit.at/api/v2/oauth/token" \
    --data-urlencode "grant_type=urn:ietf:params:oauth:grant-type:token-exchange" \
    --data-urlencode "subject_token_type=urn:ietf:params:oauth:token-type:jwt" \
    --data-urlencode "subject_token@-" \
    --data-urlencode "workload_identity_provider=${DT_WIF_PROVIDER:-gitlab}" \
    --data-urlencode "service_account=$1")"

token="$(printf '%s' "$response" | sed -n 's/.*"access_token" *: *"\([^"]*\)".*/\1/p')"
[ -n "$token" ] || { echo "no access_token in Dependency-Track response" >&2; exit 1; }
printf '%s\n' "$token"
