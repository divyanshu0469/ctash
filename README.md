# ctash

`ctash` is a small offline command stash for developers. It stores repeated single-line shell commands in a local JSON vault and gives you an interactive terminal picker for running or deleting them.

## Install

```bash
go install ./cmd/ctash
```

From a checkout, run without installing:

```bash
go run ./cmd/ctash --help
```

## Storage

By default, `ctash` stores data at:

```text
<user-config-dir>/ctash/vault.json
```

Set `CTASH_CONFIG_DIR` to use a different base directory:

```bash
export CTASH_CONFIG_DIR=/tmp/ctash-demo
```

## Usage

The picker uses Bubble Tea for terminal input, resizing, colors, borders, focus handling, and cleanup.

Open the interactive picker:

```bash
ctash
```

Picker keys:

```text
/         focus search
up/down   leave search and move through items
enter     apply selected item
x         ask to delete selected item, only when items are focused
y/n       confirm or cancel delete
esc/left  clear search from search focus, exit from item focus
right     no action
```

Create an entry interactively:

```bash
ctash create
```

Create an auto-indexed entry. The first missing numeric key is used, and ctash prints the exact apply command:

```bash
ctash create "npm test"
# Added ctash entry: 0
# Run it with: ctash apply 0
```

Create a named entry. Keys may contain letters, numbers, dots, dashes, and underscores:

```bash
ctash create dev "npm run dev"
```

Open the picker from list or apply:

```bash
ctash list
ctash apply
```

Run a named entry directly:

```bash
ctash apply dev
```

Delete an entry:

```bash
ctash drop dev
```

Open the delete picker:

```bash
ctash drop
```

Numeric entries are stable keys. `ctash apply 0` works when key `0` exists. Deleting key `0` does not rename key `1`.

## Ordering

Entries are shown by:

1. highest use count
2. most recent use
3. newest created time

## Vault Format

```json
{
  "dev": {
    "cmd": "npm run dev",
    "created_at": "2026-05-23T00:00:00Z",
    "updated_at": "2026-05-23T00:00:00Z",
    "last_used_at": "2026-05-23T00:00:00Z",
    "use_count": 3
  }
}
```

`cmd` must be one single-line shell command.

For complex setup logic, put the logic in a script and stash one command that runs the script:

```bash
./scripts/dev-up.sh
```

## Safety

`ctash` executes shell commands from the local vault through the system shell. Do not run vault files from untrusted sources.

## Development

```bash
go test ./...
```
