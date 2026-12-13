# Every

Every is a self-hosted tracker for recurring activities. Log a haircut, watering the plants or changing a filter. Every learns the rhythm from your history and can send one daily reminder through [ntfy](https://ntfy.sh).

Designed for one person using one primary device. The Svelte web app works offline after the first successful load. A Go server stores your history in SQLite and schedules reminders even when the app is closed.

## Run with Docker Compose

You'll need Git, OpenSSL and Docker with the Compose plugin. From a fresh checkout, run the following in a POSIX shell.

```sh
git clone https://github.com/svandragt/every.git
cd every
(umask 077 && printf 'EVERY_CODE=%s\nTZ=UTC\n' "$(openssl rand -hex 24)" > .env)
docker compose up -d --build
```

Open [localhost:8787](http://localhost:8787) **on the Docker host**. Enter the value of `EVERY_CODE` from `.env`. Keep this file private. Only generate it on first install.

Set your time zone in `.env` before enabling reminders. Run `docker compose up -d` after changing settings.

| Variable | Default | Purpose |
| --- | --- | --- |
| `EVERY_CODE` | Required | Shared access code of at least 16 characters. Use the generated random value. |
| `TZ` | `UTC` | Server time zone for the daily digest, e.g. `Europe/Paris`. Match your device's time zone. |
| `EVERY_PORT` | `8787` | Loopback port on the Docker host. |
| `NTFY_TOKEN` | Empty | Optional publish token for a protected topic on ntfy.sh. |

### Install on a phone

The default port only accepts connections from the host. To use a phone, put a trusted HTTPS reverse proxy on the same host and restrict access to your private network or VPN. Serve Every at the root of a dedicated hostname. Forward all paths, including `/api`, and preserve the Authorization header.

For example, with Caddy installed on the host, substitute a private DNS name that resolves to your server. This example uses Caddy's internal CA.

```Caddyfile
every.home.arpa {
    tls internal
    reverse_proxy 127.0.0.1:8787
}
```

Restrict proxy access using your firewall. Install and trust the CA's **public certificate** on the phone using a trusted transfer method, or use a certificate the phone already trusts. Never copy the CA private key. Resolve browser security warnings before entering the access code.

On iPhone, open the HTTPS site in Safari, choose **Share → Add to Home Screen**, then launch the installed app and sign in while online. Browser and Home Screen storage can be separate. The app stores your access code and cached data on that device.

## Log an activity

- Type in the bottom field to filter tasks. Tap the circle beside a match to log it. Return logs an exact match or creates a new task.
- Tap a task name to add earlier dates, rename, pause or change its schedule. Rename to an existing name to merge histories after confirmation.
- Every counts one completion per calendar day. Automatic reminders begin after three separate days. The interval is the rounded median of the last seven gaps, or all available gaps if fewer. Gaps of 6, 7 and 12 days predict a 7-day interval.
- Choose **Fixed** for a known interval or **Track only** to keep a history without reminders. Set days before due for advance notice. Swipe left to snooze until tomorrow.
- Offline changes sync when the app reconnects. Until then the server uses the last synced schedule. If two clients conflict, export local changes before reloading server data and re-entering missing changes.

## Optional daily digest

Subscribe to a random topic in the ntfy app. You can generate a topic name with `openssl rand -hex 24`. In Every's Settings, enter the same topic name without a URL, select a time and save. Leave the topic empty to disable notifications.

Anyone who knows an unprotected topic can read or publish messages. Task names are hidden by default. If you enable names, they are sent to ntfy.sh. Even with names hidden, the service receives the topic and timing.

The server checks every minute. After the chosen time, it sends one digest if anything needs attention. Overdue items return each day until completed, paused or snoozed. Delivery is best effort. Keep independent reminders for anything critical.

## Updates and backups

Keep the same Compose project name so the same named volume is mounted. The database is at `/data/every.db` inside the container. To take a consistent backup, stop the service briefly.

```sh
docker compose stop every
docker compose cp every:/data/every.db ../every-backup.db
docker compose start every
```

Protect the backup and save `.env` separately. Settings also offers a JSON export that includes the topic. Avoid `docker compose down -v` unless you intend to delete the data.

To update, back up first, then run `git pull --ff-only` and `docker compose up -d --build`. Check startup with `docker compose logs --tail 30 every`.

### Deploying to a separate Compose directory

For a running installation with private configuration, run these commands from the Git checkout on the Docker host. Substitute the existing deployment directory and Compose project name.

```sh
git pull --ff-only
./deploy.sh "$HOME/apps/every-app" every HEAD
```

The Linux script requires Bash, flock, curl, tar and Docker Compose. It expects the standard project image and named data volume, a localhost port, and an existing compose.yaml and .env. Shell variables override .env, so clear any development overrides first.

Only committed files from the selected revision enter the build. The script briefly stops Every to copy /data into a private, timestamped directory under a sibling PROJECT-backups directory. It then starts the app and checks the local homepage. Other services and deployment files stay in place. Use the script for future updates because rebuilding in the deployment directory would use its old source files.

If activation fails, the script attempts to restart the previous image. To redeploy a known good commit, replace HEAD with its SHA. Neither operation reverses database changes. Keep off-host backups and manage retention separately.

## Development

Use Go 1.25 or newer, a C compiler with CGO enabled, Node.js 24 and npm. Go embeds the built frontend, so build it before compiling or running Go.

```sh
npm ci
npx playwright install chromium
npm test
npx svelte-check
export EVERY_CODE="$(openssl rand -hex 24)"
go run .
```

For an interactive development session set `EVERY_CODE` to a random value you have saved. The standalone server defaults to `127.0.0.1:8787` and `every.db`. Override with `ADDR` and `DB_PATH`. Tests use a temporary SQLite database, a mock notification endpoint and Chromium at a mobile viewport.

## License

[GNU General Public License version 3 only](LICENSE) (GPL-3.0-only).
