# todo

A tiny command-line todo list — built as a demo project for
[goreno](https://github.com/kiall/goreno).

## Usage

```bash
go build -o todo .

./todo add "Buy groceries"
./todo add "Write docs"
./todo list
```

## Release Notes

This project uses **goreno** to manage release notes. Every user-visible change
gets a YAML release note file in `releasenotes/notes/`.

```bash
# Install goreno
go install github.com/kiall/goreno@latest

# See release notes grouped by version
goreno list

# Generate a full Markdown report
goreno report

# Lint notes for problems
goreno lint

# See what the next version would be based on unreleased changes
goreno semver-next
```
