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

## REST API

Swagger UI is available at /swagger/. See it for the complete API specification and interactive documentation.

| Description | Method | Endpoint |
|-------------|--------|----------|
| Search public Telegram channels | GET | [/api/v1/search](#search-public-telegram-channels) |
| Get media file | GET | [/api/v1/media/{id}](#get-media-file) |
| Get profile photo | GET | [/api/v1/media/profile/{id}](#get-profile-photo) |

### Search public Telegram channels

`GET /api/v1/search`

Searches public Telegram channels by one or more hashtags.

Query parameters:

* `hashtag` — one or more hashtags to search for; required.
* `blacklist` — optional list of hashtags to exclude.
* `from` — optional start date.
* `to` — optional end date.
* `media` — optional list of media types to filter by: `photo`, `image`, `video`, `audio`, `voice`, `document`.
* `mediaMode` — whether the specified media types should be included or excluded. Defaults to `exclude`.
* `sort` — result sorting: `date`, `views`, or `forwards`. Defaults to `date`.
* `order` — sorting order: `asc` or `desc`. Defaults to `asc`.

Returns an array of matching messages, including channel information, message text, views, forwarding information, and media metadata. Media and profile photos are referenced by UUIDs and can be retrieved using the corresponding endpoints.

Possible responses: `200 OK`, `400 Bad Request`, `404 Not Found`, `500 Internal Server Error`.

### Get media file

`GET /api/v1/media/{id}`

Returns the media file identified by `id`, where `id` is a UUID returned in the `mediaId` field of a search result.

The response contains the raw media data with an appropriate `Content-Type`, when known. If the media type cannot be determined, `application/octet-stream` is used.

Possible responses: `200 OK`, `404 Not Found`, `500 Internal Server Error`.

### Get profile photo

`GET /api/v1/media/profile/{id}`

Returns the profile photo identified by `id`, where `id` is a UUID returned in the `profilePhotoId` field of a search result.

The response contains the raw image data with an appropriate `Content-Type`, when known. If the image type cannot be determined, `application/octet-stream` is used.

Possible responses: `200 OK`, `404 Not Found`, `500 Internal Server Error`.
