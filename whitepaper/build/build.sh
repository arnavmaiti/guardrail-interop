#!/bin/sh
# Builds the whitepaper PDF and HTML from the Markdown sources.
# Runs inside the pinned Pandoc image; see whitepaper/build/README.md.
# Usage (from the repository root):
#   docker run --rm -v "$PWD:/data" -w /data --entrypoint sh pandoc/extra:3.7 whitepaper/build/build.sh
set -eu

WP=whitepaper
OUT=$WP/build/out
WORK=$OUT/work
rm -rf "$OUT"
mkdir -p "$WORK"

# Shift every Markdown heading one level down (outside fenced code blocks).
shift_headings() {
  awk '
    /^```/ { fence = !fence }
    !fence && /^#+ / { sub(/^/, "#") }
    { print }
  ' "$1"
}

# Front matter: drop the title, author and status lines (they come from
# metadata.yaml) and keep the disclosure and abstract.
awk 'NR > 5' "$WP/sections/00-front-matter.md" > "$WORK/00.md"

i=1
for f in "$WP"/sections/0[1-9]-*.md "$WP"/sections/10-*.md; do
  cp "$f" "$WORK/$(printf '%02d' "$i").md"
  i=$((i + 1))
done

# Appendix A: the full survey entries, renumbered A.1 to A.7. Each entry is
# its own work file so --file-scope keeps its link labels separate.
printf '# Appendix A. Full survey entries\n\nThe full entries summarized in section 3, one per mechanism.\n' \
  > "$WORK/90-a0.md"
for f in "$WP"/survey/3.[1-7]-*.md; do
  n=$(basename "$f" | cut -c3)
  shift_headings "$f" | sed -E 's/^## 3\.([1-7]) /## A.\1 /' > "$WORK/90-a$n.md"
done

# Appendix B: the test bed and the recorded results.
printf '# Appendix B. Test bed and full results\n' > "$WORK/91-b0.md"
shift_headings "$WP/experiments/README.md" \
  | sed -E 's/^## Section 5 experiments/## B.1 Test bed/' > "$WORK/91-b1.md"
shift_headings "$WP/experiments/results/results.md" \
  | sed -E 's/^## Section 5 results/## B.2 Results/' > "$WORK/91-b2.md"

# --file-scope parses each file on its own, so short link labels such as
# [api] that several survey entries define do not collide.
COMMON="--from=markdown-implicit_figures --file-scope \
  --metadata-file=$WP/build/metadata.yaml \
  --lua-filter=$WP/build/filters/repo-links.lua \
  --lua-filter=$WP/build/filters/references.lua \
  --lua-filter=$WP/build/filters/glyphs.lua \
  --resource-path=$WP"

# shellcheck disable=SC2086
pandoc $COMMON "$WORK"/*.md \
  --pdf-engine=lualatex \
  --include-in-header="$WP/build/header.tex" \
  --toc --toc-depth=1 \
  -o "$OUT/whitepaper.pdf"

# shellcheck disable=SC2086
pandoc $COMMON "$WORK"/*.md \
  --standalone --embed-resources \
  --toc --toc-depth=1 \
  -o "$OUT/whitepaper.html"

echo "Built $OUT/whitepaper.pdf and $OUT/whitepaper.html"
