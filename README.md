# History Cleaner

A simple Go program to clean bash and zsh history files by removing lines containing specific tokens.

## Features

- Remove lines containing a specified token from history files
- Automatic backup creation (can be disabled)
- Supports both bash and zsh history files
- Handles `~` in file paths

## Installation

```bash
go build -o history-cleaner
```

## Usage

```bash
./history-cleaner -token="SECRET_TOKEN" -file="~/.bash_history"
```

### Options

- `-token` (required): The token/string to search for and remove
- `-file` (required): Path to the history file (e.g., `~/.bash_history` or `~/.zsh_history`)
- `-backup` (optional): Create backup before modifying (default: `true`)
- `-dry-run` (optional): Show what would be removed without making changes (default: `false`)

### Examples

Clean bash history:
```bash
./history-cleaner -token="my-secret" -file="~/.bash_history"
```

Clean zsh history:
```bash
./history-cleaner -token="password123" -file="~/.zsh_history"
```

Disable backup:
```bash
./history-cleaner -token="sensitive-data" -file="~/.bash_history" -backup=false
```

Preview changes without modifying the file:
```bash
./history-cleaner -token="my-secret" -file="~/.bash_history" -dry-run
```

## Notes

- By default, a backup file is created with `.bak` extension before any modifications
- The program removes entire lines that contain the specified token
- The search is case-sensitive
