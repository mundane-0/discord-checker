# Discord Username Checker

Fork/adaptation of [FromAways/discord-username-checker](https://github.com/FromAways/discord-username-checker).

Checks whether a Discord username is already taken or available, with proxy support, webhooks, and background verification.

## Prerequisites
- Go 1.25+

## Usage — Linux / macOS

```bash
mkdir discord-checker
cd discord-checker
git clone https://github.com/mundane-0/discord-checker.git

# Create the config file (Discord webhook)
cat > config.json << 'CONFIG'
{
  "webhook_url": "https://discord.com/api/webhooks/..."
}
CONFIG

# Build
go build -o discord-checker .

# Launch (checks usernames from list.txt)
./discord-checker

# Or with a custom list:
./discord-checker -list=list.txt
```

## Usage — Windows

```cmd
mkdir discord-checker
cd discord-checker
git clone https://github.com/mundane-0/discord-checker.git

REM Create the config file (Discord webhook)
echo { "webhook_url": "https://discord.com/api/webhooks/..." } > config.json

REM Build
go build -o discord-checker.exe .

REM Launch:
discord-checker.exe

REM Or with a custom list:
discord-checker.exe -list=list.txt
```

## Files
- `config.json`: configuration (webhook URL). **Do not commit** — contains a sensitive URL.
- `list.txt`: list of usernames to check (one per line).
- `available.txt`: available usernames (generated automatically).
- `proxy.txt`: proxy list (generated with `--download-proxies`).

## Notes
- This project is an adaptation of [FromAways/discord-username-checker](https://github.com/FromAways/discord-username-checker).
- `config.json` is gitignored (`.gitignore`) because it contains your personal Discord webhook URL.
- The `proxy.txt`, `list.txt`, `words.txt`, and `available.txt` files are not versioned.
EOF