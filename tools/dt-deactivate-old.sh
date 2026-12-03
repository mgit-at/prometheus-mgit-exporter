#!/bin/sh
# Sets every active version of project <name> inactive except "master" and
# <keep>: only master and the current release stay active, old releases are
# kept as evidence (decision 4).
# Needs $DT_TOKEN with VIEW_PORTFOLIO and PORTFOLIO_MANAGEMENT_UPDATE.
# Usage: tools/dt-deactivate-old.sh <name> <keep>
set -eu

name="${1:?project name missing}"
keep="${2:?version to keep missing}"
: "${DT_TOKEN:?}"

dt() { curl --silent --show-error --fail -H "Authorization: Bearer ${DT_TOKEN}" "$@"; }

# the name filter of the API is not documented as exact, so jq matches it again;
# one page of 100 is enough, a later run catches the rest
projects="$(dt --get "https://deps.mgit.at/api/v1/project" \
    --data-urlencode "name=${name}" \
    --data-urlencode "excludeInactive=true" \
    --data-urlencode "pageSize=100")"

old="$(printf '%s' "$projects" | jq -r --arg name "$name" --arg keep "$keep" \
    '.[] | select(.name == $name and .active and .version != "master" and .version != $keep)
         | "\(.uuid) \(.version)"')"

printf '%s\n' "$old" | while read -r uuid version; do
    [ -n "$uuid" ] || continue
    echo "Deactivate ${name} ${version}"
    dt -X PATCH "https://deps.mgit.at/api/v1/project/${uuid}" \
        -H "Content-Type: application/json" --data '{"active": false}' > /dev/null
done
