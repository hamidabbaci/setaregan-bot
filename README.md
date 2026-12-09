# Setaregan Bot

A Go broadcast bot for **Bale (بله)**. Subscribers send `/start` in a private chat. The administrator can then broadcast a message and review earlier broadcasts. The bot uses a Telegram-compatible Go client configured for Bale's Bot API.

## Build and try it with a test bot

Use Go 1.25.1 or later. From the repository directory, build into a fresh directory so the demo starts with an empty subscriber list and history.

```sh
demo_dir=$(mktemp -d)
go build -o "$demo_dir/setaregan-bot" .
cd "$demo_dir"
```

Create a file named `.env` in that directory with the credentials of a dedicated Bale test bot and the numeric chat ID of its administrator:

```dotenv
BOT_TOKEN=replace_with_test_bot_token
ADMIN_ID=replace_with_numeric_admin_chat_id
```

Generate a separate API token once, then start the bot.

```sh
printf 'API_TOKEN=%s\n' "$(openssl rand -hex 32)" >> .env
./setaregan-bot
```

The HTTP service defaults to `127.0.0.1:9865`. Send the API token in the `Authorization: Bearer <API_TOKEN>` header for both `GET /api/history` and `POST /api/push`. Use a private backend to hold the token.

## Chat walkthrough

1. From a separate test subscriber account, open the test bot and send `/start`.
2. From the administrator's private chat, send `push Hello from Setaregan`. The test subscriber receives the text after the prefix.
3. In the administrator chat, send `history` to see the recorded messages and timestamps.

The bot loads and writes `users.json` and `history.json` in `DATA_DIR` (the working directory by default). History records broadcast requests. After each broadcast, the administrator receives counts for successful and failed sends. The API returns `sent`, `failed` and a `status` of `success`, `partial`, `failed` or `no_recipients`. Counts describe acceptance by the Bale API. Stop the bot with Ctrl+C.

Subscriber IDs, message history and local credentials belong in the running installation. Git ignores these files, and the Docker build accepts only Go sources and dependency manifests.

## Existing installations and Docker

Before replacing an older container, stop it and back up its `/app/users.json` and `/app/history.json` files. For an existing Git checkout, back up those two files before pulling the update that removes the tracked copies. Restore your own files into the new data directory before starting the bot. The existing JSON format is supported.

Compose uses a named volume mounted at `/app/data` and publishes the API on host loopback. Keep the volume when recreating the container. Run one bot instance per data directory.

Run `go test -race ./...` to check concurrent storage and error handling.
