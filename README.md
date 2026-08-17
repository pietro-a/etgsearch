# Extended Telegram search

## Usage

```
Usage:
  etgsearch [flags]
  etgsearch [command]

Available Commands:
  completion  Generate the autocompletion script for the specified shell
  help        Help about any command
  login       Telegram login session
  search      Search Telegram channels
  service     Run REST service

Flags:
      --app-hash string    app hash
      --app-id int         app id
      --auth-type string   auth mechanism, "qr" and "login" are now supported (default "qr")
      --config string      path to configuration file
  -h, --help               help for etgsearch
  -v, --version            version for etgsearch
```

## Configuration

Default configuration file name is `config.yaml`. Program looks for it in user's configuration directory (i. e. `$HOME/.config/etgsearch/` for many Linux distributions) and in current directory. Path to the configuration file could be specified with `--config` flag.

### Configuration parameters

| Parameter | YAML key | Environment variable | Command line flag | Notes |
| --------- | -------- | -------------------- | ----------------- | ----- |
| Telegram application ID | app-id | ETG_APP_ID | --app-id | Integer application ID, provided by Telegram |
| Telegram application hash | app-hash | ETG_APP_HASH | --app-hash | Application hash provided by Telegram. This is sensitive data |
| Authentication mechanism | auth-type | ETG_AUTH_TYPE | --auth-type | QR by default. QR and login authentication are supported |

## Commands

### login

Create Telegram login session. Session file is stored in user's configuration directory under `etgsearch/session/`.

```
Usage:
  etgsearch login [flags]

Flags:
  -h, --help   help for login

Global Flags:
      --app-hash string    app hash
      --app-id int         app id
      --auth-type string   auth mechanism, "qr" and "login" are now supported (default "qr")
      --config string      path to configuration file
```

### search

Search Telegram channels for the hashtags provided.

```
Usage:
  etgsearch search <hashtag1> [<hashtag2> ...] [flags]

Flags:
      --blacklist strings   blacklist channels
      --from string         get messages from date, YYYY-MM-DD
  -h, --help                help for search
      --media strings       filter by media types: "photo", "image", "video", "audio", "voice", and "document"
      --media-mode string   media filter mode: "include" or "exclude" (default "exclude")
      --order string        sorting order: "asc" or "desc" (default "asc")
  -o, --output string       output format: "plain", or "json" (default "plain")
      --page-size int       page size (default 10)
  -s, --sort string         sorting: "date", "views", or "forwards" (default "date")
      --to string           get messages to date, YYYY-MM-DD

Global Flags:
      --app-hash string    app hash
      --app-id int         app id
      --auth-type string   auth mechanism, "qr" and "login" are now supported (default "qr")
      --config string      path to configuration file
```
### service

Run REST service.
