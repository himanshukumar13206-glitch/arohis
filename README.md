# Arohi

A Telegram bot that plays songs into group voice chats, made by [@Mad_x_Avi](https://t.me/Mad_x_Avi).
The bot, playback engine and yt-dlp downloader run in one process.

<p align="center"><img src="internal/assets/dp.jpg" alt="Arohi" width="320"></p>

## What you need

| Variable | Where to get it |
|---|---|
| `BOT_TOKEN` | [@BotFather](https://t.me/BotFather) |
| `API_ID`, `API_HASH` | [my.telegram.org](https://my.telegram.org), API development tools |
| `ASSISTANT_SESSION` | Session string of a **spare** Telegram account (below) |
| `OWNER_ID` (optional) | Your numeric Telegram id, for owner commands |
| `MONGO_URI` (optional) | A MongoDB Atlas free cluster, for playlists, broadcast and `/clone` |
| `COOKIES` (usually needed) | YouTube cookies of a throwaway Google account, Netscape format |

The assistant is a normal user account that joins the voice chat, because bots cannot.
Create its session string on your own computer:

```bash
pip install kurigram
python - <<'EOF'
from pyrogram import Client
with Client("assistant", api_id=YOUR_API_ID, api_hash="YOUR_API_HASH", in_memory=True) as app:
    print(app.export_session_string())
EOF
```

Never commit these values or share them. Run one session string in one place at a time.

## Deploy on Render (free)

1. Sign in at [dashboard.render.com](https://dashboard.render.com) with GitHub.
2. **New > Blueprint**, pick this repo. Render reads `render.yaml`.
3. Fill in the variables it asks for. Optional ones can stay empty.
4. **Apply**. The first build takes several minutes.
5. The assistant connects about 2 minutes after each start, on purpose. When the log shows
   `webhook registered` and `assistant connected`, add the bot to a group, make it admin,
   start a voice chat and send `/play <song name>`.

The webhook address is taken from Render automatically.

### Free plan limits

- Little memory (512 MB) and CPU: expect slow starts, and it may run out of memory with
  several groups playing at once.
- The service sleeps after 15 minutes without web traffic. `KEEP_ALIVE=true` pings itself
  to prevent that. A free monitor such as UptimeRobot on `https://YOUR-APP.onrender.com/health`
  is a good backup.
- 750 free hours a month per workspace: enough for one service running all the time, not two.
- Disk is wiped on every restart, so songs are downloaded again. Without `MONGO_URI`,
  queues and playlists are lost too.
- YouTube often blocks server addresses. If downloads fail with "sign in to confirm
  you're not a bot", set or refresh `COOKIES`.

## Run elsewhere

```bash
cp .env.example .env   # fill it in
docker compose up --build
```

## Commands

**Everyone:** `/play`, `/queue`, `/skip`, `/pause`, `/resume`, `/stop`, `/clear`, `/playlist`,
`/ping`, `/help`, `/start`, `/clone <bot token>`, `/unclone <bot token>`

**Group admins:** `/ban`, `/unban`, `/kick`, `/mute`, `/unmute`, `/tmute <minutes>`

**Owner:** `/broadcast`, `/bstatus`, `/bcancel`, `/live`, `/clones`, `/resetclones`, `/prime`

All other settings are listed in [`.env.example`](.env.example).

## Credits and license

Arohi is maintained by [@Mad_x_Avi](https://t.me/Mad_x_Avi). It is based on
[KustMusic](https://github.com/kustbots/kustmusic) by kustbots. MIT license, see [LICENSE](LICENSE).
