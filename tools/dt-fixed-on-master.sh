#!/bin/sh
# Prints the critical and high findings of the latest release of project <name>
# that the master version no longer has, one "<vuln id> <component>" per line.
# Needs $DT_TOKEN with VIEW_PORTFOLIO and VIEW_VULNERABILITY.
# Usage: tools/dt-fixed-on-master.sh <name>
set -eu

name="${1:?project name missing}"
: "${DT_TOKEN:?}"
api="https://deps.mgit.at/api/v1"

dt() { curl --silent --show-error --fail -H "Authorization: Bearer ${DT_TOKEN}" "$@"; }

# curl output goes to a variable first: in a pipe its failure would be lost
json="$(dt "${api}/project/latest/${name}")"
release="$(printf '%s' "$json" | jq -er .uuid)"
json="$(dt --get "${api}/project/lookup" --data-urlencode "name=${name}" --data-urlencode "version=master")"
master="$(printf '%s' "$json" | jq -er .uuid)"

# suppressed findings (triaged as not affected) are left out by the API
findings() {
    printf '%s' "$1" | jq -r '
        [.[] | select(.vulnerability.severity | ascii_upcase | . == "CRITICAL" or . == "HIGH")
             | "\(.vulnerability.vulnId // error("vulnId missing")) \(.component.name // error("component.name missing"))"]
        | unique | .[]'
}
json="$(dt --get "${api}/finding/project/${release}" --data-urlencode "pageSize=1000")"
release_findings="$(findings "$json")"
json="$(dt --get "${api}/finding/project/${master}" --data-urlencode "pageSize=1000")"
master_findings="$(findings "$json")"

printf '%s\n' "$release_findings" | while read -r finding; do
    [ -n "$finding" ] || continue
    printf '%s\n' "$master_findings" | grep -qxF "$finding" || printf '%s\n' "$finding"
done
