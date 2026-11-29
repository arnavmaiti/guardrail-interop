# Whitepaper build

Builds the whitepaper PDF and HTML from the Markdown sources with Pandoc, using
the pinned `pandoc/extra:3.7` Docker image. The Markdown files stay the source
of truth; the outputs are generated and not committed.

## Build locally

From the repository root, with Docker running:

```bash
docker run --rm -v "$PWD:/data" -w /data --entrypoint sh pandoc/extra:3.7 whitepaper/build/build.sh
```

On Windows with Git Bash, prefix the command with `MSYS_NO_PATHCONV=1` and use
`$(pwd -W)` instead of `$PWD`.

Outputs go to `whitepaper/build/out/`: `whitepaper.pdf` and `whitepaper.html`.
CI builds both on every pull request that touches `whitepaper/` and attaches
them to the run as the `whitepaper-draft` artifact, kept for 30 days.

## Publish a release

Pushing a tag named `whitepaper-v<version>` builds the paper and publishes a
GitHub release with `guardrail-interop-whitepaper-<version>.pdf` and `.html`
attached ([workflow](../../.github/workflows/whitepaper-release.yml)). A tag
with a suffix, such as `whitepaper-v0.1-rc.1`, is published as a pre-release.

From an up-to-date `main`:

```bash
git tag -a whitepaper-v0.1 -m "Whitepaper v0.1"
```

```bash
git push origin whitepaper-v0.1
```

Releases are permanent links, so tag only a version you are ready to share.

## The committed PDF

[`whitepaper/guardrail-interop-whitepaper.pdf`](../guardrail-interop-whitepaper.pdf)
is a copy of the build output committed so the paper can be read directly on
GitHub. After changing the sources, rebuild and copy it:

```bash
cp whitepaper/build/out/whitepaper.pdf whitepaper/guardrail-interop-whitepaper.pdf
```

## What the build does

1. [`build.sh`](build.sh) assembles the paper in order: front matter
   (title lines replaced by [`metadata.yaml`](metadata.yaml)), sections 1 to
   10, Appendix A (the full survey entries, renumbered A.1 to A.7) and
   Appendix B (the test bed README and recorded results).
2. Pandoc parses each file on its own (`--file-scope`), so short link labels
   that several files define do not collide.
3. Three Lua filters run:
   - [`repo-links.lua`](filters/repo-links.lua) turns repository-relative links
     into GitHub URLs, so they still work in the PDF.
   - [`references.lua`](filters/references.lua) numbers every external source
     as `[n]` after its link text and appends a References section.
   - [`glyphs.lua`](filters/glyphs.lua) renders the few symbols the default
     LaTeX font lacks (● and →) as math symbols, in the PDF only.
4. [`header.tex`](header.tex) uses smaller type in tables and wraps long lines
   in code blocks.
