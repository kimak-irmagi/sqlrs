#!/usr/bin/env bash
set -euo pipefail

sqlrs_bin=${SQLRS_BIN:-sqlrs}
cd "$(dirname "${BASH_SOURCE[0]}")/.."

original=online-shop/data/users.csv
copy=online-shop/data/users-copy.csv
changed=online-shop/data/users-changed.csv

verify_rows() {
    local file=$1
    local rows
    rows=$("$sqlrs_bin" prepare online-shop -p "seed_file=$file" \
        run:psql -- --csv -c 'SELECT user_id, email, city FROM users ORDER BY user_id')
    # Composite runs also report cleanup of the temporary instance on stdout.
    diff -u "$file" <(printf '%s\n' "$rows" | sed -E '/^Deleting instance [[:xdigit:]]{32}$/d')
}

explain() {
    "$sqlrs_bin" --output json cache explain prepare online-shop -p "seed_file=$1"
}

matched_state() {
    jq -er 'select(.decision == "hit") | .cache.matchedStateId | strings | select(length > 0)'
}

verify_rows "$original"
original_state=$(explain "$original" | matched_state)
printf '%s → %s\n' "$original" "$original_state"

# The copy must already be a cache hit before preparing it.
copy_state=$(explain "$copy" | matched_state)
printf '%s → %s (cache hit)\n' "$copy" "$copy_state"
if [[ "$original_state" != "$copy_state" ]]; then
    printf 'Expected the original and the copy to share a stateId.\n' >&2
    exit 1
fi
verify_rows "$copy"

verify_rows "$changed"
changed_state=$(explain "$changed" | matched_state)
printf '%s → %s\n' "$changed" "$changed_state"
if [[ "$original_state" == "$changed_state" ]]; then
    printf 'Expected a different stateId after changing a CSV row.\n' >&2
    exit 1
fi

printf 'All three users tables match their CSV inputs.\n'
