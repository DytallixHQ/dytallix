#!/usr/bin/env bash
# Build the v2.0 whitepaper PDFs from their Markdown sources.
#
#   docs/whitepapers/build/build-pdfs.sh            # build all three
#   docs/whitepapers/build/build-pdfs.sh Technical  # build one
#
# Requires pandoc (>= 3.2) and typst (>= 0.12):  brew install pandoc typst
# Output: docs/whitepapers/pdf/Dytallix_<Name>_Whitepaper_v2.pdf
#
# Each paper must start with:
#   # Dytallix <Name> Whitepaper
#   <blank>
#   **Version ... · <date> · Network: `<chain-id>`**
set -euo pipefail

here="$(cd "$(dirname "$0")" && pwd)"
wp="$(dirname "$here")"
out="$wp/pdf"
# typst only reads files under --root, so the intermediate files live inside it.
work="$here/.tmp"
rm -rf "$work" && mkdir -p "$work"
trap 'rm -rf "$work"' EXIT

for tool in pandoc typst; do
  command -v "$tool" >/dev/null || { echo "error: $tool not found (brew install pandoc typst)" >&2; exit 1; }
done

papers=("$@")
[ ${#papers[@]} -eq 0 ] && papers=(Foundational Technical Tokenomics)
mkdir -p "$out"

for name in "${papers[@]}"; do
  src="$wp/Dytallix_${name}_Whitepaper_v2.md"
  [ -f "$src" ] || { echo "error: $src not found" >&2; exit 1; }

  title="$(sed -n '1s/^# //p' "$src")"
  meta="$(sed -n '3s/^\*\*\(.*\)\*\*$/\1/p' "$src")"
  [ -n "$title" ] && [ -n "$meta" ] || { echo "error: $src does not start with a title and a bold version line" >&2; exit 1; }
  version="$(printf '%s' "$meta" | awk -F ' · ' '{print $1}')"
  date="$(printf '%s' "$meta" | awk -F ' · ' '{print $2}')"
  network="$(printf '%s' "$meta" | awk -F ' · ' '{print $3}' | sed 's/^Network: //; s/`//g')"

  # Reproducible output: stamp the PDF with the source's last commit time.
  if [ -z "${SOURCE_DATE_EPOCH:-}" ]; then
    ts="$(git -C "$wp" log -1 --format=%ct -- "$src" 2>/dev/null || true)"
    export SOURCE_DATE_EPOCH="${ts:-0}"
  fi

  # Body without the title and version lines, which the title page carries.
  tail -n +4 "$src" > "$work/$name.md"

  pandoc "$work/$name.md" \
    --from markdown+pipe_tables+tex_math_dollars-smart \
    --to typst \
    --template "$here/template.typ" \
    --shift-heading-level-by=-1 \
    --columns=100 \
    --wrap=none \
    -V title="$title" \
    -V short-title="${title#Dytallix }" \
    -V version="$version" \
    -V date="$date" \
    -V network="$network" \
    -V logo="/assets/dytallix-logo-white.png" \
    --output "$work/$name.typ"

  # Adjust pandoc's Typst output:
  #  - left-align tables instead of centring them;
  #  - size columns to their content instead of pandoc's equal percentages;
  #  - print thousands separators inside math without the space Typst adds after a comma.
  #  - keep a paragraph that introduces a table, list, code block or equation on the
  #    same page as what it introduces.
  perl -0pi -e '
    s/align\(center\)\[#table\(/[#table(/g;
    s/columns: \(([^()]*%[^()]*)\),/"columns: " . (() = $1 =~ m{%}g) . ","/ge;
    s/(\d)\\,(?=\d)/$1","/g;
    my @part = split /(^```[^\n]*\n.*?^```[ \t]*\n)/ms, $_;
    for my $i (0 .. $#part) {
      next if $i % 2;                       # odd parts are code blocks: leave them alone
      my $code_next = $i < $#part ? "|\\z" : "";
      $part[$i] =~ s/^((?:#strong\[|#emph\[|[A-Za-z0-9`(])[^\n]*)\n(\n*)(?=#figure\(|- |\+ |\$ $code_next)/#block(sticky: true)[$1]\n$2/mg;
    }
    $_ = join "", @part;
  ' "$work/$name.typ"

  typst compile --root "$wp" "$work/$name.typ" "$out/Dytallix_${name}_Whitepaper_v2.pdf" 2>"$work/$name.log" \
    || { cat "$work/$name.log" >&2; exit 1; }
  echo "built pdf/Dytallix_${name}_Whitepaper_v2.pdf"
  unset SOURCE_DATE_EPOCH
done
