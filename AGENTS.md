# AGENTS.md

Default instructions for AI agents that work in this repository.

## Project overview

This is a curated "awesome list" of bioinformatics software written in Go. The repository consists primarily of
`README.md`, which contains categorized links to Go-based bioinformatics tools and libraries.

## General guidance

- Keep changes minimal and focused on the request.
- Prefer existing conventions in `README.md` and other markdown files.
- Run markdown linting only when it helps validate edits.

## Commands

### Setup

```bash
# Install markdownlint-cli globally (required for linting)
make init-deps

# Install pre-commit hooks
make init
```

### Linting

```bash
# Lint all markdown files (auto-fix enabled)
markdownlint '**/*.md' --fix --config=markdownlint.json
```

The pre-commit hook runs markdownlint automatically on commit.

## Markdown style rules

Configuration in `markdownlint.json`:

- Indent with 2 spaces (MD007)
- Line length limit: 120 characters (MD013)
