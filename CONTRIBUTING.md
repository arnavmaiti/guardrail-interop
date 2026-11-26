# Contributing

Thanks for your interest. The project is pre-0.1, so expect things to move.

## The one rule that matters most

**Public sources only, and cite everything.** Every claim about how a platform
or vendor behaves must link to public documentation, a public repo, a paper or
a reproducible test. Never submit your employer's or anyone else's confidential
information, including knowledge you hold only because of your job. Add new
sources to [whitepaper/sources.md](whitepaper/sources.md) with the date you
accessed them.

## How work flows

1. Open or pick an issue. Spec changes need a proposal (see
   [proposals/README.md](proposals/README.md)).
2. Branch from `main` and keep the branch short-lived.
3. Open a pull request. Every change goes through a pull request, including the
   maintainer's own.

## Commit messages

Use [Conventional Commits](https://www.conventionalcommits.org/):

- `docs:` documentation and the whitepaper
- `spec:` normative spec text
- `feat(sdk-go):`, `fix(adapter-litellm):` and similar for code
- `chore:` repo maintenance

## Style

- Plain, short sentences. Define acronyms on first use.
- Normative spec text uses RFC 2119 keywords (MUST, SHOULD, MAY).
- Markdown must pass the lint and link checks in CI.

## Conduct

All participation follows the [Code of Conduct](CODE_OF_CONDUCT.md).
