#!/usr/bin/env bash
# Maps changed btp/provider/**/*.go files to a go test -run regex.
# Reads changed file paths from stdin, one per line.
# Outputs a single regex string or "." (meaning: run everything).
#
# Usage:
#   git diff --name-only origin/main...HEAD -- 'btp/provider/**' | grep '\.go$' | bash .github/scripts/get_test_filter.sh
#
# Examples (new sub-package paths):
#   btp/provider/resources/resource_subaccount_entitlement.go   → TestResourceSubaccountEntitlement
#   btp/provider/datasources/datasource_directory_role.go       → TestDataSourceDirectoryRole
#   btp/provider/listresources/list_resource_subaccount.go      → TestSubaccountListResource
#   btp/provider/actions/action_restore_subaccount.go           → TestActionRestoreSubaccount
#   btp/provider/helpers/helper.go                              → . (full suite)
#   btp/provider/model/type_*.go                                → . (full suite)
#   btp/provider/testhelpers/testhelpers.go                     → . (full suite)
#   btp/provider/provider.go                                    → . (full suite)

# Converts snake_case to PascalCase: sub_account_role → SubAccountRole
to_pascal() {
  echo "$1" | awk 'BEGIN{FS="_"; OFS=""} {for(i=1;i<=NF;i++) $i=toupper(substr($i,1,1)) substr($i,2); print}'
}

patterns=()

while IFS= read -r file; do
  [[ -z "$file" ]] && continue

  # Get the base filename without .go and strip _test suffix
  base=$(basename "$file" .go)
  base="${base%_test}"

  case "$base" in
    resource_*)    patterns+=("TestResource$(to_pascal "${base#resource_}")")    ;;
    datasource_*)  patterns+=("TestDataSource$(to_pascal "${base#datasource_}")") ;;
    list_resource*)
      # list_resource_subaccount → SubaccountListResource (naming convention in this repo)
      name=$(echo "$base" | sed 's/^list_resource[-_]//')
      patterns+=("Test$(to_pascal "$name")ListResource")
      ;;
    action_*)      patterns+=("TestAction$(to_pascal "${base#action_}")")         ;;
    function_download_kyma_kubeconfig*)
      # Non-standard test names in this file — map explicitly
      patterns+=("TestValidateKymaKubeconfigURLSyntax")
      patterns+=("TestDenyPrivateIPs")
      ;;
    function_*)    patterns+=("TestFunction$(to_pascal "${base#function_}")")      ;;
    ephemeral_*)   patterns+=("TestEphemeral$(to_pascal "${base#ephemeral_}")")    ;;
    *)
      # helper*, model/type_*, testhelpers, provider*, configure* or anything shared
      # → can't isolate, run everything
      echo "."
      exit 0
      ;;
  esac
done

if [[ ${#patterns[@]} -eq 0 ]]; then
  echo "."
  exit 0
fi

# Deduplicate and join with | for use as a go test -run regex
printf '%s\n' "${patterns[@]}" | sort -u | tr '\n' '|' | sed 's/|$//'
