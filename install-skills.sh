#!/usr/bin/env bash
set -euo pipefail

SKILLS_SRC="skills"
SKILLS_DEST=".claude/skills"

if [ ! -d "$SKILLS_SRC" ]; then
    echo "No skills/ directory found." >&2
    exit 1
fi

for skill_dir in "$SKILLS_SRC"/*/; do
    skill_name="$(basename "$skill_dir")"
    src="$skill_dir/SKILL.md"

    if [ ! -f "$src" ]; then
        echo "Skipping $skill_name: no SKILL.md found"
        continue
    fi

    dest_dir="$SKILLS_DEST/$skill_name"
    mkdir -p "$dest_dir"
    cp "$src" "$dest_dir/SKILL.md"
    echo "Installed $skill_name -> $dest_dir/SKILL.md"
done
