#!/usr/bin/env bash
# Source this file, then call `refresh_btp_assertion <audience>` right before every
# terraform/tofu command (and on every retry attempt).
#
#   source .github/scripts/refresh_btp_assertion.sh
#   refresh_btp_assertion "https://<idp>" || exit 1
#
# It requests a NEW short-lived GitHub OIDC JWT, verifies that it is present and still
# valid for at least MIN_VALIDITY seconds, masks it in the workflow log and exports it
# as BTP_ASSERTION. The token is never printed. Requires `permissions: id-token: write`.
#
# NOTE: intentionally does not change shell options (callers run with `set +e`).

refresh_btp_assertion() {
  local audience="${1:-}"
  local min_validity="${MIN_VALIDITY:-120}"
  local jwt payload exp now enc_audience

  # Make sure that nothing below can ever be traced into the log.
  { set +x; } 2>/dev/null

  # A previous token must never be reused.
  unset BTP_ASSERTION

  if [ -z "$audience" ]; then
    echo "::error::refresh_btp_assertion: audience is missing" >&2
    return 1
  fi
  if [ -z "${ACTIONS_ID_TOKEN_REQUEST_URL:-}" ] || [ -z "${ACTIONS_ID_TOKEN_REQUEST_TOKEN:-}" ]; then
    echo "::error::GitHub OIDC is not available - the job needs 'permissions: id-token: write'" >&2
    return 1
  fi

  enc_audience=$(jq -rn --arg a "$audience" '$a|@uri')

  # The request token is passed via stdin (curl --config -) so it never shows up in the process list.
  jwt=$(printf 'header = "Authorization: Bearer %s"\n' "${ACTIONS_ID_TOKEN_REQUEST_TOKEN}" |
    curl -sSf --retry 3 --config - \
      -H "Accept: application/json; api-version=2.0" \
      -H "Content-Type: application/json" \
      "${ACTIONS_ID_TOKEN_REQUEST_URL}&audience=${enc_audience}" 2>/dev/null | jq -r '.value // empty') || jwt=""

  if [ -z "$jwt" ]; then
    echo "::error::Failed to obtain a GitHub OIDC token" >&2
    return 1
  fi

  # Mask first (to stdout, which is not captured), before anything else touches the value.
  echo "::add-mask::${jwt}"

  # Check that the token is active: 'exp' must be at least $min_validity seconds ahead.
  payload=$(printf '%s' "$jwt" | cut -d. -f2 | tr '_-' '/+')
  while [ $(( ${#payload} % 4 )) -ne 0 ]; do payload="${payload}="; done
  exp=$(printf '%s' "$payload" | base64 -d 2>/dev/null | jq -r '.exp // empty' 2>/dev/null)
  now=$(date +%s)

  if [ -z "$exp" ] || [ "$exp" -le $(( now + min_validity )) ]; then
    echo "::error::GitHub OIDC token is missing an expiry or is about to expire" >&2
    return 1
  fi

  export BTP_ASSERTION="$jwt"
  return 0
}
