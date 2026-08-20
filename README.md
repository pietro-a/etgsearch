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
  server      Run REST server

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
| Telegram application ID | telegram.app-id | ETG_TELEGRAM_APP_ID | --app-id | Integer application ID, provided by Telegram |
| Telegram application hash | telegram.app-hash | ETG_TELEGRAM_APP_HASH | --app-hash | Application hash provided by Telegram. This is sensitive data |
| Authentication mechanism | telegram.auth-type | ETG_TELEGRAM_AUTH_TYPE | --auth-type | QR by default. QR and login authentication are supported |
| Server address and port | server.addr | ETG_SERVER_ADDR | --addr | 0.0.0.0:8080 by default |
| Media cache TTL | server.media-cache-ttl | ETG_SERVER_MEDIA_CACHE_TTL | | TTL in seconds, 5400 seconds by default |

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
### server

Run REST server.

```
Usage:
  etgsearch server [flags]

Flags:
      --addr string   server address and port (default "0.0.0.0:8080")
  -h, --help          help for server

Global Flags:
      --app-hash string    app hash
      --app-id int         app id
      --auth-type string   auth mechanism, "qr" and "login" are now supported (default "qr")
      --config string      path to configuration file
```

## Swagger

There is Swagger at `/swagger/`, use it to get REST API help.
