# KMShare

A clean, customizable file manager and file sharing server in one Docker container. It is built on
[File Browser](https://github.com/filebrowser/filebrowser) 2.63.23, with its own interface, an easy user editor,
personalization and security fixes. The interface is available in English and Hungarian (the file manager in 30+ languages).

![Files](docs/files.png)

- **Files** - upload (drag and drop, resumable), folders, edit, rename, move, search, preview, download as an archive
- **Drives and folders** - the administrator chooses in the browser which drives or folders of the machine are served; the rest stays hidden
- **Sharing** - links with an optional password and expiry, QR code
- **Users** - the first user is the administrator, who adds the others and decides what each of them may do
  (read, upload, edit, rename, delete, share) and where (**all folders** or **only the selected ones**)
- **Two-step sign-in** - codes of an authenticator app besides the password, computed on your own server; required for everybody
  unless the administrator makes an exception for a user
- **Personalize** - theme, accent color, background, rounding, text size, spacing and font, for yourself or for everyone;
  the administrator can also set the name, logo, wallpaper and custom CSS
- **Sign-in page** - its own logo, title, welcome text, color, theme, background image, position and box style, with a preview
- **Protection** - runs as a normal user, limits password guessing, strict content security policy, no command execution, nothing is loaded from other sites

| Drives and folders | Users | Personalize |
| --- | --- | --- |
| ![Drives](docs/drives.png) | ![Users](docs/users.png) | ![Personalize](docs/personalize.png) |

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
| `KMSHARE_DRIVES` | where the drives are mounted on the machine (`/media` and `/home` are always included) | `/mnt` |
| `PUID`, `PGID` | the owner of the files | `1000` |
| `KMSHARE_NAME`, `KMSHARE_LOCALE` | name and language (`en`, `hu`, ...), first start only | `KMShare`, `en` |
| `KMSHARE_ADMIN_USER`, `KMSHARE_ADMIN_PASSWORD` | first user, first start only; at least 12 characters | `admin`, generated |
| `KMSHARE_TRUST_PROXY` | `true` only behind your own reverse proxy | `false` |

### Drives

`docker-compose.yml` attaches `/mnt`, `/media` and `/home`, but nothing on them is served until the administrator ticks it at **Drives and folders**.
The choice applies at once to every user and share link. The settings folder of KMShare and the hidden folders
of the users (`/home/*/.ssh`, `.config`...) are never served, even if everything around them is.
KMShare works as `PUID:PGID`, so it can only open and change what that user can. Another place can be attached as `/some/folder:/srv/name`,
best in a `docker-compose.override.yml`.
If a folder is mounted directly at `/srv` (the way before 1.2), all of it is shared at first. When moving from that to the new
`docker-compose.yml`, the old folder becomes `KMShare` in the root: old share links and folder rights have to be set again.

Update: `docker compose pull && docker compose up -d`. Backup: the `config` folder.

Lost phone: use a recovery code, ask an administrator (Users > the user > Reset), or run `docker compose exec kmshare kmshare reset-2fa admin`.

Forgotten password: `docker compose stop && docker compose run --rm kmshare passwd admin 'NewPassword123' && docker compose up -d`

## Security

File Browser was archived on 2026-09-01 and gets no more security fixes, so KMShare does not use its old binary: it builds the
same version from source with current dependencies and [fixes](filebrowser/kmshare.patch). Of the advisories open at the end of 2026 these are closed:

| Advisory | Problem |
| --- | --- |
| GHSA-c4fr-5f24-4wrj | deleting folders without the right to delete |
| GHSA-7w29-q235-57m9 | symbolic links leading around the folder rules |
| GHSA-448h-jr2h-3vhp, GHSA-39cx-23x9-5c8p | memory exhaustion through subtitles and commands |
| GHSA-8q5j-8wcr-8v2v | archive downloads hanging on named pipes |
| GHSA-v7vv-5wj2-gfcj | sessions surviving a password change |

Still open upstream, with low severity: a share link belongs to the path, so it stays after the file is renamed or deleted by somebody else
and would show a new file of the same name (delete unused links in Settings > Share management); parallel uploads may exceed their declared size.

Good to know:

- Two-step sign-in is TOTP (RFC 6238): the clock of the server has to be right. The keys are in `config/twofactor.json`, so protect the backups of
  `config`. Share links do not need it; give them a password if necessary. Upgrading from before 1.3 signs everybody out once.
- KMShare itself speaks HTTP. At home or over a VPN that is fine; on the internet use an HTTPS reverse proxy (and `KMSHARE_TRUST_PROXY=true`).
- Leave "Allow users to signup" off, or set a default folder first: new users would see everything.
- The global rules in the settings are overridden inside the folders selected for a user.
- After the first start you can remove `KMSHARE_ADMIN_PASSWORD` from `.env`; it is stored only as a hash.

## Development

`server/` is a small Go program (its only dependency draws the QR code): it starts File Browser on a private socket and adds the interface (`server/web`).
`filebrowser/kmshare.patch` holds the changes to File Browser. `docker build .` runs the unit tests of both; `tests/e2e.py` and `tests/drives_e2e.py` are browser tests (Playwright).

License: Apache 2.0, see [LICENSE](LICENSE) and [NOTICE](NOTICE).
