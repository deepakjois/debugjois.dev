#!/usr/bin/env bash
set -euo pipefail

# Shrink new image attachments in Google Drive, so the sync below pulls the
# smaller files. A failure here should not hold back publishing notes.
./debugjois-site optimize-attachments || echo "Warning: optimizing attachments failed; continuing."

# Sync daily notes from Google Drive
./debugjois-site sync-notes-obsidian

# Commit any changes; capture output to detect whether a commit was made
commit_args=()
if [ "${GITHUB_ACTIONS:-}" = "true" ]; then
  commit_args+=(--skip-ci)
fi
commit_output=$(./debugjois-site commit-notes "${commit_args[@]}" 2>&1)
echo "$commit_output"

if echo "$commit_output" | grep -q "No changes to commit."; then
  echo "No changes detected, skipping build and upload."
  exit 0
fi

git push
./debugjois-site build
./debugjois-site upload
