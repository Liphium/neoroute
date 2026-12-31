#!/usr/bin/env bash
set -euo pipefail

if [[ $# -gt 1 || (${1:-} != "" && ${1:-} != "--apply") ]]; then
  echo "Usage: $0 [--apply]" >&2
  exit 2
fi

cd -- "$(dirname -- "${BASH_SOURCE[0]}")/.."
repo=$(gh repo view --json nameWithOwner --jq .nameWithOwner)
base=main
branch_prefix="release-please--branches--$base"
pending_label="autorelease: pending"

# Use the configured component names to map module paths to Release Please branches.
modules=$(jq -er --slurpfile releases release-please-config.json --arg prefix "$branch_prefix" '
  .["dependency-tree"][][] | .path as $path
  | ($releases[0].packages[$path] // error("missing release configuration for " + $path))
  | (.component // "") as $component
  | [$path, ($prefix + (if $component == "" then "" else "--components--" + $component end))]
  | @tsv
' "${PKG_RELEASER_CONFIG:-pkg-releaser.json}")

pulls=$(gh pr list --repo "$repo" --base "$base" --label "$pending_label" --limit 1000 \
  --json number,headRefName,isCrossRepository)
plan=()
while IFS=$'\t' read -r module branch; do
  number=$(jq -r --arg branch "$branch" '
    .[] | select(.headRefName == $branch and (.isCrossRepository | not)) | .number
  ' <<< "$pulls")
  if [[ -n "$number" ]]; then
    plan+=("$number"$'\t'"$module"$'\t'"$branch")
  fi
done <<< "$modules"

if (( ${#plan[@]} == 0 )); then
  echo "No pending release PRs for $repo:$base."
  exit 0
fi

printf 'Release PRs to squash merge into %s:%s, in order:\n' "$repo" "$base"
for entry in "${plan[@]}"; do
  IFS=$'\t' read -r number module branch <<< "$entry"
  printf '  #%s  %s\n' "$number" "$module"
done
echo "Each merge waits for its Release workflow before the next PR is refreshed."

if [[ ${1:-} != "--apply" ]]; then
  echo "Preview only. Run with --apply to confirm and merge."
  exit 0
fi
read -r -p "Proceed? [y/N] " answer
[[ "$answer" == "y" || "$answer" == "Y" ]] || exit 0

wait_for_release() {
  local sha=$1 run attempt
  # GitHub may take a moment to list the push-triggered Release run.
  for ((attempt = 0; attempt < 24; attempt++)); do
    run=$(gh run list --repo "$repo" --workflow releaser.yml --branch "$base" \
      --event push --commit "$sha" --limit 1 --json databaseId --jq '.[0].databaseId // empty')
    if [[ -n "$run" ]]; then
      gh run watch "$run" --repo "$repo" --exit-status
      return
    fi
    sleep 5
  done
  echo "No Release run found for $sha. Stopping before the next merge." >&2
  return 1
}

for entry in "${plan[@]}"; do
  IFS=$'\t' read -r number module branch <<< "$entry"
  # The prior release can regenerate this PR with newer dependency versions.
  pr=$(gh pr view "$number" --repo "$repo" \
    --json state,baseRefName,headRefName,headRefOid,isCrossRepository,isDraft,labels)
  if ! head=$(jq -er --arg base "$base" --arg branch "$branch" --arg label "$pending_label" '
    select(.state == "OPEN" and .baseRefName == $base and .headRefName == $branch)
    | select((.isCrossRepository or .isDraft) | not)
    | select(any(.labels[]; .name == $label))
    | .headRefOid | select(length > 0)
  ' <<< "$pr"); then
    echo "PR #$number is no longer ready for this plan. Run the preview again." >&2
    exit 1
  fi

  echo "Merging #$number ($module) at $head"
  gh pr merge "$number" --repo "$repo" --squash --match-head-commit "$head"
  merged=$(gh pr view "$number" --repo "$repo" --json state,mergeCommit)
  if ! sha=$(jq -er 'select(.state == "MERGED") | .mergeCommit.oid // empty' <<< "$merged"); then
    echo "PR #$number has not merged. Stopping before the next merge." >&2
    exit 1
  fi
  wait_for_release "$sha"
done
