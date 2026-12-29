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

# (Optional) Create the config file for webhook notifications.
# The checker works without it — available usernames are saved to available.txt.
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

REM (Optional) Create the config file for webhook notifications.
REM The checker works without it - available usernames are saved to available.txt.
echo { "webhook_url": "https://discord.com/api/webhooks/..." } > config.json

REM Build
go build -o discord-checker.exe .

REM Launch:
discord-checker.exe

REM Or with a custom list:
discord-checker.exe -list=list.txt
```


## Proxy sources
Proxies are downloaded automatically when you pass `--download-proxies` (merged from public lists by: proxifly, FusionProxies, proxy-free, jetkai, proxmint, hookzof, clarketm, dwyl, proxyscrape, monosans, TheSpeedX, mmpx12, roosterkid, vakhov, sunny9577, zloi-user). You get working proxies out of the box — no manual setup needed.

## Files
- `config.json`: (optional) configuration (webhook URL). **Do not commit** — contains a sensitive URL. The checker runs fine without it.
- `list.txt`: list of usernames to check (one per line).
- `available.txt`: available usernames (generated automatically).
- `proxy.txt`: proxy list (generated with `--download-proxies`).

## Notes
- This project is an adaptation of [FromAways/discord-username-checker](https://github.com/FromAways/discord-username-checker).
- `config.json` is gitignored (`.gitignore`) because it contains your personal Discord webhook URL.
- **Webhook is optional.** If you do not create `config.json`, the checker still runs and saves available usernames to `available.txt`. Webhook notifications may fail or be unreliable depending on your Discord webhook setup — if notifications stop working, just rely on `available.txt`.
- The `proxy.txt`, `list.txt`, `words.txt`, and `available.txt` files are not versioned.
EOF