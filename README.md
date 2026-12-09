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

Run `./setaregan-bot` on an isolated development machine. The current version opens an HTTP service on port 9865 on all interfaces. Its broadcast and history routes have no access control. Use test chats and keep this port inaccessible to other clients.

## Chat walkthrough

1. From a separate test subscriber account, open the test bot and send `/start`.
2. From the administrator's private chat, send `push Hello from Setaregan`. The test subscriber receives the text after the prefix.
3. In the administrator chat, send `history` to see the recorded messages and timestamps.

The bot loads and writes `users.json` and `history.json` in its working directory. History records broadcast requests; delivery failures are logged separately. Stop the bot with Ctrl+C.
