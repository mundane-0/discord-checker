# Discord Username Checker

Fork/adaptation de [FromAways/discord-username-checker](https://github.com/FromAways/discord-username-checker).

Vérifie si un pseudonyme Discord est déjà pris ou disponible, avec support des proxies, des webhooks et de la vérification en arrière-plan.

## Prérequis
- Go 1.25+

## Utilisation — Linux / macOS

```bash
mkdir discord-checker
cd discord-checker
git clone https://github.com/mundane-0/discord-checker.git

# Créer le fichier de configuration (webhook Discord)
cat > config.json << 'EOF'
{
  "webhook_url": "https://discord.com/api/webhooks/..."
}
EOF

# Compiler
go build -o discord-checker .

# Lancer (vérifie les pseudonymes de list.txt)
./discord-checker

# Ou avec une liste personnalisée :
./discord-checker -list=list.txt
```

## Utilisation — Windows

```cmd
mkdir discord-checker
cd discord-checker
git clone https://github.com/mundane-0/discord-checker.git

REM Créer le fichier de configuration (webhook Discord)
echo { "webhook_url": "https://discord.com/api/webhooks/..." } > config.json

REM Compiler
go build -o discord-checker.exe .

REM Lancer :
discord-checker.exe

REM Ou avec une liste personnalisée :
discord-checker.exe -list=list.txt
```

## Fichiers
- `config.json` : configuration (webhook URL). **Ne pas committer** — contient une URL sensible.
- `list.txt` : une liste de pseudonymes à vérifier (un par ligne).
- `available.txt` : pseudonymes disponibles (généré automatiquement).
- `proxy.txt` : liste de proxies (générée avec `--download-proxies`).

## Notes
- Ce projet est une adaptation de [FromAways/discord-username-checker](https://github.com/FromAways/discord-username-checker).
- `config.json` est ignoré par git (`.gitignore`) car il contient votre webhook Discord personnel.
- Les fichiers `proxy.txt`, `list.txt`, `words.txt` et `available.txt` ne sont pas versionnés.