<div align="center">
  <h1>Gloss</h1>
  <p><em>A local-first command glossary for your terminal.</em></p>
</div><br/>

<!-- Badges-->

<p align="center">
  <img alt="Go" src="https://img.shields.io/badge/Go-1.25%2B-00ADD8?logo=go&logoColor=white"/>
  <img alt="Platform" src="https://img.shields.io/badge/platform-macOS%20%7C%20Linux-2f855a"/>
  <img alt="Version" src="https://img.shields.io/badge/version-v0.1.2-111827"/>
  <a href="https://github.com/Architeg/gloss/releases">
  <img
    alt="GitHub release downloads"
    src="https://img.shields.io/github/downloads/Architeg/gloss/total?label=Downloads&style=flat"
  />
  </a>
  <a href="https://github.com/Architeg/gloss/stargazers">
    <img alt="GitHub stars" src="https://img.shields.io/github/stars/Architeg/gloss?label=Stars&style=flat" />
  </a>
  <a href="https://worksfine.dev">
    <img alt="WorksFine.dev" src="https://img.shields.io/badge/WorksFine.dev-Apps%20%26%20Tools-111827"/>
  </a>
  <a href="#-support-gloss">
    <img alt="Support Gloss" src="https://img.shields.io/badge/%E2%AD%90%20Support-Gloss-2563eb"/>
  </a>
</p>

<!-- Featured badges -->

<p align="center">
  <a href="https://www.uneed.best/tool/gloss">
    <img src="https://www.uneed.best/EMBED1B.png" alt="Published on Uneed" height="44" />
  </a>

  <a href="https://www.producthunt.com/products/gloss?embed=true&utm_source=badge-featured&utm_medium=badge&utm_campaign=badge-gloss">
    <img src="https://api.producthunt.com/widgets/embed-image/v1/featured.svg?post_id=1138925&theme=dark&t=1777916961103" alt="Gloss - A command glossary for your terminal | Product Hunt" height="40" />
  </a>

  <a href="https://devhunt.org/tool/gloss">
    <img src="https://worksfine.dev/images/badges/devhunt.svg" alt="Featured on DevHunt" height="40" />
  </a>
</p>

Gloss keeps reusable shell commands organized, searchable, and ready when you need them.

I built it because I kept searching for the same commands while useful snippets and aliases were scattered across shell history, notes, and config files. Gloss brings them together in one local tool, with descriptions, tags, fast TUI search, config scanning, and safe managed alias sync.

<p align="center">
  <img src="assets/gloss-logo-dark-h2-home-screen.png" alt="Gloss logo" width="840"/>
</p>

## Features

- Save shell commands with descriptions and tags
- Browse, search, filter, add, edit, and delete entries in a TUI
- Scan zsh/bash configs for aliases, simple functions, and executable scripts
- Import only the scan suggestions you choose
- Add managed aliases without writing to your shell config immediately
- Preview and sync aliases into one dedicated managed block
- Create backups only when sync changes an existing shell file
- Store everything locally under `~/.config/gloss/`

## Platform support

- Officially supported: macOS with zsh
- Officially supported: Linux with bash
- Release architectures: `amd64` and `arm64`
- Not officially supported yet: Windows

Default shell files:

- zsh → `~/.zshrc`
- bash → `~/.bashrc`
- bash scan also includes `~/.bash_aliases`

Existing config is never overwritten automatically. You can edit `~/.config/gloss/config.yaml` if you want to change shell or scan paths.

## Installation

### Option 1 - Install script

```bash
curl -fsSL https://raw.githubusercontent.com/Architeg/gloss/main/scripts/install.sh | bash
```

By default, the script installs Gloss to:

```bash
~/.local/bin/gloss
```

If the install directory is not in `PATH`, an interactive install offers to add it to `~/.zshrc` or `~/.bashrc`. You can decline. When no interactive terminal is available, the installer prints the exact line to add manually. The installer never invokes `sudo`; after updating the file, restart the terminal or run the printed `source` command.

Install a specific version:

```bash
curl -fsSL https://raw.githubusercontent.com/Architeg/gloss/main/scripts/install.sh -o /tmp/gloss-install.sh
VERSION=v0.1.2 bash /tmp/gloss-install.sh
```

### Option 2 - Homebrew

```bash
brew install Architeg/tap/gloss
```

### Option 3 - Manual install

Download the correct ZIP and `checksums.txt` from [GitHub Releases](https://github.com/Architeg/gloss/releases). Verify the ZIP before extracting it.

Example for macOS Apple Silicon:

```bash
grep -E '^[0-9a-fA-F]{64}  gloss-darwin-arm64\.zip$' checksums.txt > gloss.sha256
test "$(wc -l < gloss.sha256)" -eq 1
shasum -a 256 -c gloss.sha256
unzip gloss-darwin-arm64.zip
mkdir -p "$HOME/.local/bin"
install -m 0755 gloss-darwin-arm64 "$HOME/.local/bin/gloss"
gloss version
```

### Option 4 - Go install

With Go 1.25 or newer:

```bash
go install github.com/Architeg/gloss/cmd/gloss@latest
```

## Updates

Check the latest stable release without changing the installed executable:

```bash
gloss update
```

For a standalone installation, explicitly verify and install an available update:

```bash
gloss update --install
```

For Homebrew:

```bash
brew upgrade Architeg/tap/gloss
```

On the first TUI launch, Gloss asks whether it may check GitHub for updates automatically. The choice can be changed later in **Settings**. Automatic checks run at most once per configured interval, stay quiet when current or offline, and never install updates.

## Quick start

Launch the TUI:

```bash
gloss
```

Or use direct CLI commands:

```bash
gloss help
gloss version
gloss list
gloss list --tag git
gloss scan
gloss add
gloss edit <command>
gloss delete <command>
gloss alias add
gloss alias sync
gloss alias delete <name>
```

## TUI overview

Main sections:

- **Commands** — browse, search, filter, open, add, edit, and delete saved commands
- **Add** — create a command entry with description and tags
- **Scan** — review aliases/functions/scripts found in configured scan paths
- **Aliases** — add, view, preview, sync, and delete managed aliases
- **Settings** — view paths and turn automatic update checks on or off
- **Readme** — built-in help

```diff
   ____ _
  / ___| | ___  ___ ___
 | |  _| |/ _ \/ __/ __|  https://github.com/Architeg/gloss
 | |_| | | (_) \__ \__ \  Command glossary and alias helper
  \____|_|\___/|___/___/  v0.1.2 • by Architeg


+ Commands        Browse saved commands
  Add             Add a new entry
  Scan            Find aliases, functions, and scripts
  Aliases         Manage aliases and sync to zshrc
  Settings        Configure update checks and paths
  Readme          Open docs in browser



[› GitHub Sponsors]  [› Ko-fi]
```

Common keys:

- `↑` / `↓` — move
- `Enter` — open, select, or confirm
- `Esc` — go back
- `q` — quit
- `/` — search where available
- `F` — filter where available
- `Space` — toggle scan/import items where available

## Commands screen

The **Commands** screen is the main glossary browser.

You can:

- browse saved entries grouped by tag
- open entry details
- add new entries
- edit existing entries
- delete entries
- search by command/description
- filter by tag

Entries without tags are shown under **Untagged**.

```diff

───────────────────────────── Commands ─────────────────────────────                          

Search:   > substring in command or description                                              
Tag:      > exact tag                                                                        


› Category: Git
───────────────────────

+ gs                    git status
  ga                    git add .
  gc                    git commit -m
  gp                    git push                                                     


› Category: Tools
───────────────────────

  nano                  Open nano editor
  serve                 Start a local static file server
  updatebrew            brew update && brew upgrade                                               


› Category: Network
───────────────────────

  headers               curl -I
  pingg                 ping github.com
  myip                  curl ifconfig.me
  dns                   dig
  speed                 networkQuality



/ Search │ F Filter │ E Edit │ D Delete │ A Add │ ↑↓ Move │ Enter Open │ Esc Back │ Q Quit  
```


## Scan and import

Gloss can detect:

- aliases from your configured shell file
- zsh aliases from `~/.zshrc`
- bash aliases from `~/.bashrc` and `~/.bash_aliases`
- simple shell functions
- executable files in configured scan directories

Scan suggestions are selected by default. Use the TUI **Scan** screen to toggle and import only the entries you want.

Imported scan entries are intentionally added without tags by default. This keeps bulk import fast; you can tag entries later.

## Managed aliases

Gloss treats managed aliases as normal glossary entries with extra sync behavior.

Add a managed alias:

```bash
gloss alias add
```

Preview and sync from the TUI, or sync directly:

```bash
gloss alias sync
```

Gloss writes aliases only inside this managed block:

```zsh
# >>> gloss aliases >>>
alias git-status='git status'
alias routes='ip route show table'
# <<< gloss aliases <<<
```

Alias names can include hyphens after the first character, for example
`git-status`. To pass arguments, use `gloss alias add` with the name `routes`
and target `ip route show table`. After syncing, open a fresh Bash or Zsh
session and run:

```bash
routes main
routes 10520
```

Bash and Zsh append those arguments when they expand the alias. Gloss stores
and syncs the alias; it does not process the arguments itself.

When syncing, Gloss will:

1. Build the managed alias block
2. Replace the existing Gloss-managed block if it exists
3. Append the block if it does not exist
4. Leave unrelated shell config untouched

If the generated block already matches the shell file, Gloss does not rewrite the file and does not create a backup.

Delete a managed alias:

```bash
gloss alias delete <name>
```

Then sync again to remove it from the managed block.

## Safety and backups

Backups are created only when:

- the shell file already exists
- sync is actually going to modify it

No backup is created when:

- Gloss creates a missing shell file for the first time
- sync detects there is no change to write

Backup names look like this:

```bash
~/.zshrc.gloss.bak-20260423-223500
~/.bashrc.gloss.bak-20260423-223500
```

Old Gloss-created backups are pruned automatically.

## Configuration

Gloss stores config and data under:

```bash
~/.config/gloss/
```

Typical files:

```bash
~/.config/gloss/config.yaml
~/.config/gloss/gloss.db
```

Example macOS/zsh config:

```yaml
shell_file: /Users/yourname/.zshrc
storage_path: /Users/yourname/.config/gloss
scan_paths:
  - /Users/yourname/.zshrc
use_color: true
```

Example Linux/bash config:

```yaml
shell_file: /home/yourname/.bashrc
storage_path: /home/yourname/.config/gloss
scan_paths:
  - /home/yourname/.bashrc
  - /home/yourname/.bash_aliases
use_color: true
```

## Uninstall

Remove the binary:

```bash
rm -f "$HOME/.local/bin/gloss"
```

If installed system-wide:

```bash
sudo rm -f /usr/local/bin/gloss
```

If installed with Homebrew:

```bash
brew uninstall Architeg/tap/gloss
```

Optional: remove local data and config:

```bash
rm -rf "$HOME/.config/gloss"
```

Optional: remove the managed alias block from `~/.zshrc` or `~/.bashrc`:

```zsh
# >>> gloss aliases >>>
# ...
# <<< gloss aliases <<<
```

If you added Gloss to your `PATH`, remove the corresponding line from your shell config:

```bash
export PATH="$HOME/.local/bin:$PATH"
```

## What Gloss is not

Gloss is not a shell replacement, history analyzer, package manager, AI command explainer, full shell plugin manager, or cloud sync product.

It is a small local utility for documenting, finding, importing, and safely syncing useful shell commands.

## Development

Clone the repo:

```bash
git clone https://github.com/Architeg/gloss.git
cd gloss
```

Run locally:

```bash
go run ./cmd/gloss
```

Build:

```bash
go build ./cmd/gloss
```

Check version:

```bash
go run ./cmd/gloss version
```

## ⭐ Support Gloss

If Gloss saves you time or becomes part of your workflow, you can [share it](https://twitter.com/intent/tweet?url=https://github.com/Architeg/gloss&text=Gloss%20%E2%80%94%20A%20small%20command%20glossary%20for%20your%20terminal.), [give it a star](https://github.com/Architeg/gloss/stargazers), or support the project here:

[![GitHub Sponsors](https://img.shields.io/badge/GitHub%20Sponsors-support-ea4aaa?logo=githubsponsors&logoColor=white)](https://github.com/sponsors/Architeg)  
[![Ko-fi](https://img.shields.io/badge/Ko--fi-support-FF5E5B?logo=kofi&logoColor=white)](https://ko-fi.com/architeg)

## Contributing

Issues, suggestions, and small focused PRs are welcome.

Please keep changes simple, readable, and focused on the core workflow.

Thanks to everyone who contributes to Gloss. ❤️

See the [contributors graph](https://github.com/Architeg/gloss/graphs/contributors).

## License

MIT. See [LICENSE](./LICENSE).
