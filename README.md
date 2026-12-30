# gmail-categorizer

A CLI tool that connects to Gmail via IMAP and generates statistics about email distribution by recipient address. Designed for catch-all inbox analysis.

## Features

- Connect to Gmail via IMAP with App Password authentication
- Generate statistics by recipient (`to`) address
- Interactive TUI for email triage with batch archiving
- Local web UI for browsing groupings, previewing messages and batch archiving
- List all mailboxes/labels in your account
- Special handling for catch-all addresses (admin@, hi@, email@) - groups by sender instead
- Multiple output formats: table, JSON, CSV
- Flexible configuration: CLI flags, environment variables, config file
- Secure password storage using OS keychain (macOS Keychain, Windows Credential Manager, Linux Secret Service)

## Installation

```bash
go install github.com/josegonzalez/gmail-categorizer/cmd/gmail-categorizer@latest
```

Or build from source:

```bash
git clone https://github.com/josegonzalez/gmail-categorizer.git
cd gmail-categorizer
make build
```

## Prerequisites

### Gmail App Password

1. Go to [Google Account Security](https://myaccount.google.com/security)
2. Enable 2-Step Verification if not already enabled
3. Go to [App Passwords](https://myaccount.google.com/apppasswords)
4. Select "Mail" and your device, then click "Generate"
5. Copy the 16-character password

## Usage

The CLI has five subcommands: `stats`, `triage`, `web`, `mailboxes`, and `config`.

### Stats Command

Generate statistics about email distribution:

```bash
# Interactive password prompt
gmail-categorizer stats -u your-email@gmail.com

# With environment variable
export GMAIL_CATEGORIZER_IMAP_PASSWORD="your-app-password"
gmail-categorizer stats -u your-email@gmail.com

# With config file
gmail-categorizer stats -c ~/gmail-categorizer.yaml

# Different output formats
gmail-categorizer stats -u your-email@gmail.com -f json
gmail-categorizer stats -u your-email@gmail.com -f csv > stats.csv
```

Rows tied on count are ordered by address, and rows in the by-sender list by sender and then recipient, both following `--sort-order`. The same inbox always gives the same rows, including with `--limit`.

### Triage Command

Interactive TUI for batch email management:

```bash
# Launch triage interface
gmail-categorizer triage -u your-email@gmail.com -k

# With keychain (recommended for repeated use)
gmail-categorizer triage -u your-email@gmail.com --keychain
```

The triage interface allows you to:
- View emails grouped by recipient address, largest first and then by address, with each grouping's destination folder
- Preview the subjects of the highlighted grouping without opening it
- Browse subject lines within each group, and open a message to read its body
- Open a grouping's search in Gmail
- Archive entire groups with a single action

Groupings view keys:

| Key | Action |
| --- | --- |
| `↑`/`k`, `↓`/`j` | Move the cursor |
| `K`, `J` | Scroll the highlighted grouping's subject preview |
| `space` | Select a grouping for batch archiving |
| `enter` | View the grouping's messages |
| `a` | Archive the selected groupings, or the highlighted one |
| `g` | Open the grouping's search in Gmail in your browser |
| `f` | Show all groupings, or only those grouped by sender |
| `q` | Quit |

In the messages view, `enter` opens the highlighted message, `s` cycles the sort order (messages with the same subject are newest first), `a` archives the grouping and `esc` goes back. In the message view, `↑`/`↓`/`pgup`/`pgdn` scroll the body, `a` archives the grouping and `esc` goes back to the messages. Message bodies are fetched without marking them as read; HTML-only messages are shown as plain text.

When archiving, emails are moved to `automated/<local_part>` folders based on the grouping address. For example, emails grouped under `notifications@example.com` are archived to the `automated/notifications` folder. Groupings made by sender are archived to a folder named after the sender's domain, without subdomains: both `alerts@monitor.com` and `alerts@mail.monitor.co.uk` go to `automated/monitor`.

### Web Command

Serve the triage workflow as a local web UI:

```bash
gmail-categorizer web -u your-email@gmail.com -k

# Listen on a different port
gmail-categorizer web -u your-email@gmail.com -k --listen 127.0.0.1:9000
```

Then open `http://127.0.0.1:8080`. The web UI lets you:
- Skim every grouping with its message count, destination folder and a scrollable list of its subjects
- Filter to groupings made by sender
- Open a grouping to sort its messages, open it as a Gmail search, or archive it
- Read a message, stepping through the grouping with previous and next
- Select several groupings and archive them together
- Switch between light and dark mode

<table>
  <tr>
    <td align="center" valign="top" width="50%">
      <img src=".github/assets/screenshots/groupings.png" alt="Groupings list with subject previews"><br>
      <sub>Groupings list with subject previews</sub>
    </td>
    <td align="center" valign="top" width="50%">
      <img src=".github/assets/screenshots/grouping.png" alt="A grouping's messages"><br>
      <sub>A grouping's messages</sub>
    </td>
  </tr>
  <tr>
    <td align="center" valign="top" width="50%">
      <img src=".github/assets/screenshots/message.png" alt="A message open in the web UI"><br>
      <sub>A message open in the web UI</sub>
    </td>
    <td align="center" valign="top" width="50%">
      <img src=".github/assets/screenshots/mobile.png" alt="Groupings list on a phone" width="160"><br>
      <sub>Groupings list on a phone</sub>
    </td>
  </tr>
  <tr>
    <td align="center" valign="top" width="50%">
      <img src=".github/assets/screenshots/groupings-dark.png" alt="Groupings list in dark mode"><br>
      <sub>Groupings list in dark mode</sub>
    </td>
    <td></td>
  </tr>
</table>

Keyboard shortcuts: `j`/`k` move (next and previous on a message), `x` selects, `o` or `enter` opens, `e` archives, `f` toggles the filter, `s` cycles the sort and `u` goes back. Every archive asks for confirmation first. On a phone, the subject lists are hidden and the archive button moves to the bottom of the screen while groupings are selected.

The page follows your system's light or dark setting. The button next to Refresh steps through system, light and dark, and the choice is remembered in a cookie for a year. HTML messages are always shown on a white background. The colors need a browser that supports the CSS `light-dark()` function, which the major browsers have had since mid-2024.

While an archive runs, a bar across the top of the page fills as messages are moved, with a line showing how many messages and which grouping are left. Large groupings are moved in chunks so the bar keeps moving. If an archive fails part way, the messages already moved stay archived and the rest stay in the grouping. Without JavaScript, the archive still works and the page waits until it is done.

The inbox is loaded once at startup. Archiving removes groupings from the page without fetching the inbox again; use Refresh to pick up new mail. Messages are fetched without marking them as read, HTML messages are shown in a sandboxed frame, and remote images are blocked.

Each request is logged to stderr with its method, path, status, response size and duration, for example `2026/11/19 09:42:01 GET /groupings/notifications@example.com 200 8312B 1.204ms`. Form contents are not logged.

The web UI has no authentication and listens on `127.0.0.1` by default. Listening on any other address prints a warning, because anyone who can reach the port can read and archive your mail.

### Mailboxes Command

List all available mailboxes/labels:

```bash
gmail-categorizer mailboxes -u your-email@gmail.com -k
```

### Config Generate Command

Print a config file built from flags:

```bash
gmail-categorizer config generate -u your-email@gmail.com --mailbox "[Gmail]/All Mail" --limit 20 > ~/gmail-categorizer.yaml
```

The output is always YAML and contains every setting, using the default for any flag not given. `--format` sets the `output.format` value in the file, which `stats` uses. Environment variables and any existing config file are ignored, and the password is never included.

### Keychain Storage

Store your password securely in the OS keychain to avoid entering it each time:

```bash
# First run: prompts for password and stores it in keychain
gmail-categorizer stats -u your-email@gmail.com --keychain

# Subsequent runs: retrieves password from keychain automatically
gmail-categorizer stats -u your-email@gmail.com --keychain

# Store password from environment variable in keychain
GMAIL_CATEGORIZER_IMAP_PASSWORD="your-app-password" gmail-categorizer stats -u your-email@gmail.com --keychain

# Delete stored password from keychain
gmail-categorizer stats -u your-email@gmail.com --delete-keychain
```

To use the keychain without passing `--keychain` each time, set `imap.keychain: true` in the config file or `GMAIL_CATEGORIZER_IMAP_KEYCHAIN=true` in the environment. `--keychain=false` turns it off for a single run. While it is on, a password given another way, such as by flag or environment variable, is saved to the keychain.

```bash
gmail-categorizer config generate -u your-email@gmail.com -k > ~/gmail-categorizer.yaml
gmail-categorizer web
```

The keychain feature uses:
- **macOS**: Keychain Access
- **Windows**: Windows Credential Manager
- **Linux**: Secret Service (GNOME Keyring, KWallet)

### Options

Global flags:
```
  -c, --config string       config file (default: $HOME/gmail-categorizer.yaml)
  -h, --help                help for gmail-categorizer
  -v, --version             version for gmail-categorizer
```

Stats command flags:
```
  -u, --username string     Gmail username/email address
  -p, --password string     Gmail app password (prefer stdin or env var)
  -m, --mailbox string      mailbox to analyze (default "INBOX")
  -k, --keychain            use OS keychain to store/retrieve password
      --delete-keychain     delete stored password from keychain and exit
  -f, --format string       output format: table, json, csv (default "table")
  -l, --limit int           limit number of results (0 = unlimited)
      --sort-by string      sort by: count, address (default "count")
      --sort-order string   sort order: asc, desc (default "desc")
```

Triage command flags:
```
  -u, --username string     Gmail username/email address
  -p, --password string     Gmail app password (prefer stdin or env var)
  -k, --keychain            use OS keychain to store/retrieve password
      --delete-keychain     delete stored password from keychain and exit
```

Web command flags:
```
  -u, --username string     Gmail username/email address
  -p, --password string     Gmail app password (prefer stdin or env var)
  -k, --keychain            use OS keychain to store/retrieve password
      --delete-keychain     delete stored password from keychain and exit
      --listen string       address to listen on (default "127.0.0.1:8080")
```

Mailboxes command flags:
```
  -u, --username string     Gmail username/email address
  -p, --password string     Gmail app password (prefer stdin or env var)
  -k, --keychain            use OS keychain to store/retrieve password
```

Config generate command flags:
```
  -u, --username string         Gmail username/email address
  -k, --keychain                set imap.keychain, so commands use the OS keychain without --keychain
  -m, --mailbox string          mailbox to analyze (default "INBOX")
      --server string           IMAP server (default "imap.gmail.com")
      --port int                IMAP port (default 993)
      --timeout duration        how long to wait for the IMAP server (default 30s)
  -f, --format string           value for output.format, used by stats: table, json, csv (default "table")
  -l, --limit int               limit number of results (0 = unlimited)
      --sort-by string          sort by: count, address (default "count")
      --sort-order string       sort order: asc, desc (default "desc")
      --group-by-from strings   addresses to group by sender, replaces the defaults (default [admin@,hi@,email@])
      --listen string           address the web UI listens on (default "127.0.0.1:8080")
```

## Configuration

Configuration can be provided via:

1. CLI flags (highest priority)
2. Environment variables
3. Config file
4. Defaults (lowest priority)

### Environment Variables

```bash
export GMAIL_CATEGORIZER_IMAP_USERNAME="your-email@gmail.com"
export GMAIL_CATEGORIZER_IMAP_PASSWORD="your-app-password"
export GMAIL_CATEGORIZER_OUTPUT_FORMAT="json"
export GMAIL_CATEGORIZER_WEB_LISTEN="127.0.0.1:8080"
```

### Config File

The first of these files that exists is used, unless `--config` names another one:

1. `~/gmail-categorizer.yaml`
2. `$XDG_CONFIG_HOME/gmail-categorizer.yaml`, or `~/.config/gmail-categorizer.yaml` if `XDG_CONFIG_HOME` is not set
3. `./gmail-categorizer.yaml`

Create it by hand or with [`config generate`](#config-generate-command):

```yaml
imap:
  username: your-email@gmail.com
  # password: set via env var or stdin for security
  # Store the password in, and read it from, the OS keychain (default: false)
  keychain: true
  mailbox: INBOX
  # How long to wait for the server when connecting, logging in or
  # selecting a mailbox (default: 30s)
  timeout: 30s

output:
  format: table
  sort_by: count
  sort_order: desc
  limit: 0

special:
  group_by_from:
    - admin@
    - hi@
    - email@
    - support@

web:
  listen: 127.0.0.1:8080
```

## Special Address Handling

For catch-all inboxes, emails to certain addresses (like admin@, hi@, email@) are grouped by sender instead of recipient. This helps identify who is sending emails to these generic addresses. Set the list with `special.group_by_from` in the config file.

`triage` and `web` give each sender its own grouping, using the first recipient of each message. They also group mail by sender when the sender's own address is on the list, such as `admin@company.com`, whichever address it was sent to. `stats` only looks at recipients.

Example output:

```
Emails by Recipient Address:
+----------------------+-------+
| To Address           | Count |
+----------------------+-------+
| user@yourdomain.com  | 150   |
| sales@yourdomain.com | 75    |
+----------------------+-------+
| Total                | 225   |
+----------------------+-------+

Emails to Special Addresses (grouped by sender):
+----------------------+----------------------+-------+
| To Address           | From Address         | Count |
+----------------------+----------------------+-------+
| admin@yourdomain.com | noreply@service.com  | 45    |
| admin@yourdomain.com | alerts@monitor.io    | 23    |
| hi@yourdomain.com    | newsletter@news.com  | 12    |
+----------------------+----------------------+-------+
```

## Development

```bash
# Run tests
make test

# Build
make build

# Format code
make fmt

# Run all checks
make all

# Regenerate the web UI screenshots in this README
make screenshots
```

`make screenshots` needs Chrome installed. It serves the web UI over the made-up inbox in `scripts/screenshots/inbox.go`, so it does not connect to a mail account. Run it after changing how the web UI looks. Fonts and form controls come from the operating system, so the images differ slightly between platforms; the committed ones are made on macOS.

## License

MIT
