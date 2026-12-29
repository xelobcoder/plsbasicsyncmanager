#!/usr/bin/env bash
set -e

cd "$(dirname "$0")"

if ! git rev-parse --is-inside-work-tree >/dev/null 2>&1; then
    echo "Error: This folder is not a git repository yet. Run 'git init' and add your remote 'origin' first."
    read -r -p "Press Enter to close..."
    exit 1
fi

if [ -z "$(git status --porcelain)" ]; then
    echo "No changes to commit."
    read -r -p "Press Enter to close..."
    exit 0
fi

branch="$(git branch --show-current)"
branch="${branch:-main}"
commit_message="${1:-"chore: sync manager updates ($(date '+%Y-%m-%d %H:%M'))"}"

git add .
git commit -m "$commit_message"

if git push -u origin "$branch"; then
    echo "Changes committed and pushed successfully to origin/$branch."
else
    echo "Failed to push changes. Check your git remote and authentication."
fi

read -r -p "Press Enter to close..."
