# KMShare

A clean, customizable file manager and file sharing server in one Docker container. It is built on the official
release of [File Browser](https://github.com/filebrowser/filebrowser) 2.63.23, with its own interface, an easy user editor,
personalization and extra protection. The interface is available in English and Hungarian (the file manager in 30+ languages).

![Files](docs/files.png)

- **Files** - upload (drag and drop, resumable), folders, edit, rename, move, search, preview, download as an archive
- **Sharing** - links with an optional password and expiry, QR code
- **Users** - the first user is the administrator, who adds the others and decides what each of them may do
  (read, upload, edit, rename, delete, share) and where (**all folders** or **only the selected ones**)
- **Personalize** - theme, accent color, background, rounding, text size, spacing and font, for yourself or for everyone;
  the administrator can also set the name, logo, wallpaper, welcome text and custom CSS
- **Protection** - runs as a normal user, limits password guessing, command execution is off

| Users | Personalize |
| --- | --- |
| ![Users](docs/users.png) | ![Personalize](docs/personalize.png) |

## Install

```bash
git clone https://github.com/Lapi17/KMShare.git && cd KMShare
cp .env.example .env      # set the folder to share, the port and the first password
mkdir -p files config
docker compose up -d
```

Open `http://<server>:8810`. If you left `KMSHARE_ADMIN_PASSWORD` empty, the generated one is in `docker compose logs kmshare`.
It is also in the app catalog of [LapiOS](https://github.com/Lapi17/LapiOS-Linux).

| Setting | Meaning | Default |
| --- | --- | --- |
| `KMSHARE_PORT` | web port | `8810` |
| `KMSHARE_FILES`, `KMSHARE_CONFIG` | the shared folder and the settings folder | `./files`, `./config` |
| `PUID`, `PGID` | the owner of the files | `1000` |
| `KMSHARE_NAME`, `KMSHARE_LOCALE` | name and language (`en`, `hu`, ...), first start only | `KMShare`, `en` |
| `KMSHARE_ADMIN_USER`, `KMSHARE_ADMIN_PASSWORD` | first user, first start only; at least 12 characters | `admin`, generated |
| `KMSHARE_TRUST_PROXY` | `true` only behind your own reverse proxy | `false` |

Update: `docker compose pull && docker compose up -d`. Backup: the `config` folder.

Forgotten password: `docker compose stop && docker compose run --rm kmshare passwd admin 'NewPassword123' && docker compose up -d`

## Security - please read

File Browser was archived on 2026-09-01 and gets no more security fixes. KMShare closes these known holes in front of it:
[deleting folders without the right to delete](https://github.com/filebrowser/filebrowser/security/advisories/GHSA-c4fr-5f24-4wrj),
[memory exhaustion through commands](https://github.com/filebrowser/filebrowser/security/advisories/GHSA-39cx-23x9-5c8p) and
[through subtitles](https://github.com/filebrowser/filebrowser/security/advisories/GHSA-448h-jr2h-3vhp).
What remains, and what to do about it:

- Use it on the home network or over a VPN. On the internet, put it behind HTTPS and another layer of sign-in.
- A symbolic link in an allowed folder gives access to its target within the shared folder, even if the target is not selected.
- Changing a password does not end the running sessions (up to 12 hours, renewed while in use). Changed permissions apply immediately; deleting the user ends access.
- A share link belongs to the path: if the file is renamed and another one takes its name, the link shows the new one.
- Leave "Allow users to signup" off, or set a default folder first: new users would see everything.
- Global rules (Settings) are overridden inside the folders selected for a user.

## Development

`server/` is a small Go program without dependencies: it starts File Browser on a private socket and adds the interface (`server/web`).
`docker build .` runs the unit tests; `tests/e2e.py` is a browser test (Playwright) for the interface and the permissions.

License: Apache 2.0, see [LICENSE](LICENSE) and [NOTICE](NOTICE).
