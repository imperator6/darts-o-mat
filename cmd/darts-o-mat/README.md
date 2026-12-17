# darts-o-mat (server)

The web app for playing darts: enter throws, the score is counted automatically. Part of [darts-o-mat](../../README.md); throws can also come from cameras via [darts-o-cam](../darts-o-cam/README.md).

## Game modes

- **X01** (e.g. 301 or 501): play down from the start score to exactly 0. To finish, depending on the setting any dart, a double, or a double/triple ("Master Out"). The game page suggests a checkout.
- **Segment training** gives everyone the same random target each round by default. The first to 20 hits wins. Choose **Inner**, **Outer**, **Double** or **Triple** for an exact field, **Single** for either single field or **Any field** for the whole number.
  - Choose the **Around the Clock** training preset to work through 1 to 20 in order, with the bull at the end. You can turn off **Bull** or replace **Any field** with **Double** or **Triple** before you start.
  - Open **Customize training** to choose a range and play in ascending, descending or random order. For T20 practice, select only **Triple** and set both numbers to 20. For bull practice, select only **Bull**.
  - Choose shared or personal targets. Enter 0 to change every round, or set how many steps it takes to change. Each hit on the target normally moves one step. On a shared target, everyone contributes to the change, even within a turn. Only your own hits count towards winning.
  - Play to a hit count, hit every selected target at least once, or reach the end of the sequence. To play to the end, choose ascending order, separate targets for each player, and one step per change. You can enable skips: a double or triple on the target moves two or three steps and still counts as one hit. Skips also work when playing to a hit count with at least one step per change. If the bull is enabled in a sequence game, it comes last and cannot be skipped.
  - At the round limit, the player furthest along the sequence wins a sequence game; when playing to clear every target, whoever hit the most distinct targets wins. The form warns when there are more targets than rounds and only one target per round.
- **Cricket**: close the numbers 15 to 20 and the bull by hitting each three times (a single counts once, a double twice, a triple three times). Once you have closed a number, more hits on it score points, as long as an opponent hasn't closed it yet. You win the leg when you have closed all numbers and nobody has more points than you. In the variant "Cut-Throat" the points go to your opponents instead, and you win when nobody has fewer points than you. You can also play the numbers 10 to 20 (known as "Tactics"). The game page shows each player's marks per number.
- **Free throw**: throw wherever you like, one player or several in turns of three darts. There is no score and no winner, and it goes on until you leave or the round limit is reached; its point is the heatmap of your darts on the game page and on the statistics page. It has no legs, sets or bull-off, isn't open for strangers, takes no bots and isn't played as a tournament.

Whoever finishes first wins the leg immediately. When starting a game you choose how many legs are needed to win ("First to 3"); each leg is started by the next player. Optionally the legs are played in sets ("First to 3 sets of 3 legs"): whoever wins the legs of a set first wins the set, and whoever wins enough sets wins the game; each set is started by the next player. Who starts the first leg can be decided by a bull-off (option when starting a game): everyone throws one dart at the bull, the closest starts – with cameras to the millimeter, when every dart has a position (else bullseye beats bull beats the rest). Optionally every turn has a time limit (30 seconds to 5 minutes): whoever takes longer misses the turn, and after three missed turns in a row they leave the game. The limit also counts for the bull-off dart (who misses the time is out of the bull-off) and for pulling the darts out (then darts-o-mat does it and the next player is up). Games and tournaments open for strangers always have one, so nobody who went away holds the others up. A leg lasts at most 100 rounds, or fewer if you choose so (10 to 50, under "More options"): after the last round the player ahead wins the leg – in X01 the lowest rest, in Around the Clock the furthest target, in segment training the most hits, in Cricket the most points (in Cut-Throat the fewest), then the most marks. Of players who are level, the one who threw later in the round wins. Free throw simply ends there.

## Tournaments

Every game mode can also be played as a tournament: under "Format" on the start page choose a knockout tournament ("Knockout tournament") or all against all ("Round robin"), with 3 to 32 players – you, your guests and invited friends, brought together in its lobby like a game's. Starting it draws the order at random. On the tournament's page you start the games one after another; the bracket or the table fills in by itself, and below you see everyone's statistics in this tournament. Invited friends accept once for the whole tournament. Whoever leaves a running tournament ("Leave tournament") is out of it, and the others play on: the matches they played stay, those they didn't go to their opponents without a game ("walkover"). In a round robin they keep their place in the table but can't win the tournament. Only when nobody who is still in it can win anymore does the tournament end without a winner.

## Start

Download the server for your system from the [latest release](https://github.com/sj14/darts-o-mat/releases/latest) ([Linux](https://github.com/sj14/darts-o-mat/releases/latest/download/darts-o-mat_linux_amd64.tar.gz), [macOS](https://github.com/sj14/darts-o-mat/releases/latest/download/darts-o-mat_darwin_arm64.tar.gz) / [Intel](https://github.com/sj14/darts-o-mat/releases/latest/download/darts-o-mat_darwin_amd64.tar.gz), [Windows](https://github.com/sj14/darts-o-mat/releases/latest/download/darts-o-mat_windows_amd64.zip); arm64 versions are on the release page), unpack it and start it (in the Linux archive the program is `usr/bin/darts-o-mat`):

```sh
./darts-o-mat
```

On Linux, packages install it as a service ([.deb](https://github.com/sj14/darts-o-mat/releases/latest/download/darts-o-mat_linux_amd64.deb) for Debian, Ubuntu and Raspberry Pi OS, [.rpm](https://github.com/sj14/darts-o-mat/releases/latest/download/darts-o-mat_linux_amd64.rpm) for Fedora and openSUSE; arm64 versions are on the release page):

```sh
sudo apt install ./darts-o-mat_linux_amd64.deb
```

```sh
sudo systemctl enable --now darts-o-mat
```

(`sudo dnf install ./darts-o-mat_linux_amd64.rpm` for the .rpm.) The service listens on port 3000 and keeps the data in `/var/lib/darts-o-mat`; how to change the options is written at the top of `/usr/lib/systemd/system/darts-o-mat.service`. One line that picks the right file for your computer (Linux and macOS), checks it against the release's checksums and, run again later, updates it:

```sh
curl -fsSL https://raw.githubusercontent.com/sj14/darts-o-mat/main/install.sh | bash -s -- --server
```

(`--dry-run` only shows what it would do, `--version 1.2.3` takes another release. Without a package manager for .deb or .rpm, and on macOS, it puts the program into `~/.local/bin`.)

Or from the source, with [Go](https://go.dev/dl/) installed, from the project folder:

```sh
go run ./cmd/darts-o-mat
```

Then open <http://localhost:3000> in the browser. On phones and tablets in the same network, open the address darts-o-mat shows when it starts (e.g. `http://192.168.1.23:3000`). The interface follows your browser's language (English or German, otherwise English); change it with the flag at the top right once you're logged in. The data is stored in the file `darts-o-mat.db` in the current folder. To back it up, stop darts-o-mat and copy `darts-o-mat.db` together with `darts-o-mat.db-wal` and `darts-o-mat.db-shm`, if they are there.

Options:

- `-addr :8080` – listen on another port
- `-max-login-failures 10` – lock a username for 15 minutes after that many failed logins, and a whole network after five times as many, as protection against guessing passwords (the default; `0` turns it off)
- `-client-ip-header X-Forwarded-For` – behind a proxy or ingress: the header it passes the visitor's address in, so the limit per network works (only if all requests come through that proxy)
- `-log-requests` – write a line for every request to the log (method, path, status, time), e.g. to look for a problem. Off by default: otherwise the log only shows the start and errors
- `-no-update-check` – don't ask GitHub for the latest release; the footer then never says that a newer version is available (see [updates](#updates))
- `-pprof localhost:6060` – for developers: serves Go's profiles (CPU, memory, goroutines) on that address, e.g. for `go tool pprof http://localhost:6060/debug/pprof/profile`. Off by default; keep it on `localhost`, there is no login
- `-turnstile-site-key …` and `-turnstile-secret-key …` – only for servers that strangers can register on: registering then needs a [Cloudflare Turnstile](https://developers.cloudflare.com/turnstile/) check ("I am not a robot"). Without both keys nothing is checked, and nothing from Cloudflare is loaded. An admin can turn the check off and on again on the admin page. The keys can also be set as `DARTS_O_MAT_TURNSTILE_SITE_KEY` and `DARTS_O_MAT_TURNSTILE_SECRET_KEY`.

Behind a proxy that provides HTTPS, the proxy has to send `X-Forwarded-Proto: https` (Caddy, Traefik and the nginx ingress do; plain nginx needs `proxy_set_header X-Forwarded-Proto $scheme;`), otherwise the login cookie isn't marked as HTTPS-only.

### On NixOS

With the flake of this repository: add `inputs.darts-o-mat.url = "github:sj14/darts-o-mat";` to your system's flake, and to its configuration:

```nix
imports = [ darts-o-mat.nixosModules.darts-o-mat ];
services.darts-o-mat = {
  enable = true;
  openFirewall = true; # port 3000
  # Keys as NAME=value lines (DARTS_O_MAT_DSN, DARTS_O_MAT_TURNSTILE_SITE_KEY, ...), outside the Nix store:
  # environmentFile = "/run/secrets/darts-o-mat";
  # Every other option, e.g. for PostgreSQL (with DARTS_O_MAT_DSN in the environment file):
  # extraFlags = [ "-db" "postgres" ];
};
```

The games are kept in `/var/lib/darts-o-mat`.

### In a container

Instead of Go, [Docker](https://www.docker.com) (or Podman) is enough. From the project folder:

```sh
docker build -f Containerfile -t darts-o-mat .
```

```sh
docker run -d -p 3000:3000 -v darts-o-mat:/data darts-o-mat
```

The data is kept in the volume `darts-o-mat`. Options go after the image name, e.g. `docker run … darts-o-mat -max-login-failures 5`.

The released image is `ghcr.io/sj14/darts-o-mat` (amd64 and arm64; `latest` is the newest stable release), so there is no need to build it: `docker run -d -p 3000:3000 -v darts-o-mat:/data ghcr.io/sj14/darts-o-mat`.

### On Kubernetes

With the [Helm](https://helm.sh) chart (one pod, the games in a volume):

```sh
helm install darts oci://ghcr.io/sj14/charts/darts-o-mat
```

Common settings, e.g. `helm install darts … --set ingress.enabled=true --set ingress.hosts[0].host=darts.example.com --set ingress.hosts[0].paths[0].path=/`; behind the ingress also `--set config.clientIPHeader=X-Forwarded-For`, so the limit on failed logins works per network. For PostgreSQL instead of the volume: `--set config.database=postgres --set postgresql.enabled=true` starts a simple PostgreSQL along with it; for a PostgreSQL server of your own instead `--set config.database=postgres --set config.postgres.dsn='postgres://…'` (or `config.postgres.existingSecret`). Only with PostgreSQL the server can run in several pods, e.g. `--set replicaCount=3`; an update then replaces them one by one without a break. All options with their comments: [`deploy/helm/darts-o-mat/values.yaml`](../../deploy/helm/darts-o-mat/values.yaml).

### With PostgreSQL instead of a file

```sh
docker run -d --name darts-postgres -e POSTGRES_PASSWORD=geheim -e POSTGRES_DB=darts-o-mat -p 5432:5432 postgres
```

```sh
go run ./cmd/darts-o-mat -db postgres -dsn "postgres://postgres:geheim@localhost:5432/darts-o-mat?sslmode=disable"
```

Instead of `-dsn` the environment variable `DARTS_O_MAT_DSN` works too, better for the password: options show up in the list of processes.

## Updates

The footer of every page says "Version … available" when there is a newer release. For that the server asks GitHub for the latest release when it starts and then once a day; GitHub sees the server's address and the version, nothing else. `-no-update-check` turns this off. Nothing is updated by itself: download the new version from the [release page](https://github.com/sj14/darts-o-mat/releases/latest) (or run the install line above again, or pull the new container image) and start it. The server updates the database on startup and keeps your data.

If you run several PostgreSQL replicas, stop all old replicas and back up the database before installing the version that changes the statistics column types. Start the new replicas after the backup completes.

## Local caller recordings

Caller recordings are for local development only and are not supplied in downloads.
Keep downloaded archives, recordings and installed packs in `local/presentation/`
in your checkout. That folder and audio files anywhere in the repository are
ignored by Git; container and package builds exclude private media separately.
Do not add recordings to source, release folders or packages.

There is no redistribution-approval prerequisite for this local-only work, but
the source's download or voice generator's terms still apply. Keeping a file
local does not grant unrestricted rights or permission to publish it.

The voices come from the [Darts-Caller community project](https://github.com/Peschi90/darts-caller).
These three ZIP downloads are supported:

- [Joey — English](https://darts-downloads.peschi.org/soundfiles/en-US-Joey-Male-v9.zip)
- [Daniel — German](https://darts-downloads.peschi.org/soundfiles/amazon/de-DE-Daniel-Male.zip)
- [Vicki — German](https://darts-downloads.peschi.org/soundfiles/amazon/de-DE-Vicki-Female.zip)

The [legacy voice catalogue](https://github.com/lbormann/darts-caller/blob/master/assets/caller_profiles.py)
lists more voices, but other or changed ZIPs are not supported here yet.
Downloading sends your address to the download host; darts-o-mat never downloads
voices itself.

1. Whoever runs darts-o-mat creates a caller folder on the **computer running
   darts-o-mat**, not just on the phone or computer used to play. In a checkout,
   use `local/presentation/callers`.
2. Set `-caller-dir local/presentation/callers` when starting darts-o-mat, or set
   the environment variable `DARTS_O_MAT_CALLER_DIR` to that folder. This is a
   one-time operator setting, not a web-admin permission.
3. Copy one or more of the downloaded ZIPs directly into that folder. **Do not
   unpack them.** Restart darts-o-mat; it prepares the voices before opening.
4. Open **Settings → Sounds & animations**, enable **Caller**, select a voice and
   press **Preview**. The settings page has the same download links and steps.

The server's user account needs permission to read the ZIPs and create folders
and files there. Caller storage must support hard links (e.g. NTFS, ext4 or APFS).
The original ZIPs are kept; existing voice folders are never replaced.
Missing phrases (such as a set win) stay silent and are listed in the startup log.
Without a caller folder, sound effects and animations still work normally.

For a container, mount the folder read-write and set its path **inside** the
container, alongside your usual database options:

```sh
--mount type=bind,source=/srv/darts-callers,target=/callers \
--env DARTS_O_MAT_CALLER_DIR=/callers
```

Create `/srv/darts-callers` first and give the container's user write permission.
For a system service, give its service account that permission and allow the
folder in any filesystem sandbox.

If preparation fails, read the startup log, finish copying the supported ZIP,
check permissions and restart. An interrupted, incomplete voice folder is never
advertised: move that folder aside before retrying. Do not remove a working
voice folder or another process's files. Repeated starts leave installed voices
and ZIPs unchanged; deleting a ZIP does not uninstall a voice.

With several replicas, prepare once with a single writer before rollout, then
give every replica the same prepared folders (read-only is fine). Do not have
several replicas prepare a shared folder at once. There is no live folder watch:
new ZIPs and changed recordings take effect after restart.

## Playing

1. On your first visit create an account ("Register"). Every account is also your player. You may enter an email address; it is optional, nothing is sent to it yet, and you can change or remove it under "Settings". The first account is an **admin** of the server: under "Settings" → "Open administration" it closes the registration once everybody has an account (e.g. if darts-o-mat is publicly reachable), turns the "I am not a robot" check off and on again if the server has its keys, writes the imprint and the privacy policy, which every page links at the bottom (until they have a text, they say that there is none yet), and can make other accounts admins (by their username) or take the role away again. It shows statistics of the server at the top (accounts, active players, games, darts, boards). It also lists the accounts (the newest, or found by username or email) with when they registered and were last active, and can disable an account (it can't log in anymore until enabled again) or delete it; admins first lose their role. The last admin can't give it up.
2. Choose the game mode and its settings and create the game: it opens its **lobby**, with you in it. Next time the form already shows the settings of your last game of that mode. Tournaments, who starts, a time per turn, the round limit and games open to strangers are under "More options". Players with their own account are added under **Freunde** by username (up to 100, counting the requests you sent); once they accept the request, you can **invite** them in the lobby, and they accept there. The start page lists your friends next to the new game, those online first. The friend list shows who is online or in a game (the start page and the lobby too); "Appear offline" under "Settings" hides that about you.
3. In the lobby, add fellow players without an account as **guest players** (a name is enough; up to 100), choose everyone's board, invite friends, and press **Start game** once everyone invited has answered. Who throws first is drawn then. You delete guests under "Settings". A player is in one game or tournament at a time: while someone is still in a running game, waits in a lobby or takes part in a tournament that isn't over, they can't start, join or accept another one (the message links to it); finish or leave it first. When you start a new game, the message offers to leave the other one and create the new game with the settings you chose in one step. Your guests can play at the same time as you, e.g. on a second board: when you have guests, the start form asks who is in the lobby first.
   Nobody around? Add a **bot** to practise against: darts-o-mat throws for it, a dart every second and a half; like another player's, its darts can't be entered, taken back or corrected. You set its strength with a slider (weak on the left, strong on the right). The slider shows how far its darts land from where it aims, its spread in millimeters, and about what it plays in the game's mode, while you move it (in X01 e.g. 25 mm about a 35 average, 15 mm 55, 8 mm 88). In the game its name shows the spread, e.g. "Bot (20.0 mm)". Several bots can play in one game, you can have up to five. Bots play only in games you set up yourselves, not in games open for strangers or in tournaments, and never among themselves: when you leave, your bots leave with you. Under "Statistics" the games against bots are apart from those against people ("Against bots"), so a win against a bot doesn't count as one against a person; the bots have no statistics of their own.
4. Enter every throw: click the field on the drawn board, or the black ring around it for a miss (it shows as e.g. "M7", beside the 7, like the misses the cameras locate). On a phone the rings are small: "Show keypad" swaps the board for keys, and "Show dartboard" swaps it back; each device remembers its choice. On the keypad first choose single, double or triple, then tap the number – the keys then read e.g. "D20" or "T20". For the bull "Bull" (with "Double" it becomes "Bullseye"; there is no triple bull), for misses "Miss". All players with an account can enter throws on their own device.
   The next dart tile has a moving dashed border in the current player's color to show which throw is expected, also when it shows a suggested checkout. It stops while waiting for the darts to be pulled.
5. Mistyped or misdetected? Tap the dart in the running visit or in the history and choose what was really hit, on the keys or on the board. "Undo last dart" undoes the last dart.
6. After a visit every device shows what it scored, large over the board. Sounds, the caller and animations are set per browser under **Settings → Sounds & animations** (your name in the top bar, then the "Sounds & animations" tab): sound effects and animations are on by default (subtle animations, 50 % volume), the caller is off until you switch it on and install a voice (see above). The caller can announce darts (off by default), visit totals, checkouts and wins; each has its own switch. Effect bundles are "Classic" and "Quiet"; animation bundles "Classic" and "Minimal", at "Subtle" or "Full" intensity (a system setting for reduced motion always keeps it subtle). Every section has a **Preview**. The choices stay in this browser and are not sent to the server, so each device can differ. The top of the game page keeps "🔊 Sound on"/"🔇 Sound off" as a quick mute of all audio without changing your other choices. Browsers may require a click or tap on each new game page before allowing sounds; this does not mean your saved sound choice was turned off. If the top says "🔈 Click for sound", click it – important when the cameras enter the throws and you don't touch anything else. Throws that happened while the page was hidden, offline or not yet unlocked, and corrections or undone darts, are never announced afterwards.
7. When a game is over, the last dart can still be corrected for a while, e.g. if the cameras got it wrong: until one of the players starts or joins another game or tournament, or for one minute after the last dart. In a tournament the winner goes on at once; starting the next match makes the earlier results final.
   For another round with the same settings, press "Rematch" on the banner: your players sit in the new game on the same boards, the others of the game get an invitation (also if you aren't friends) and see the button turn into "To the rematch". Against your guests alone it starts right away.
8. Had enough? Everybody can leave with "Leave game" (you leave with your guests): the others play on without you, and the game ends if fewer than two players would be left (in free throw one player may go on alone). When your leaving ends the game, in a game of one account alone or with only two players left, the button says "Abort game"; the game stays in the list but doesn't count in the statistics. In free throw the button says "End" once only your players are left, and your darts stay in your heatmap. All players of a game are equal: nobody is the host, everybody enters the darts of their own players.
9. Under "Settings" you can change your email and your password (you stay logged in on that device, everywhere else you are logged out), delete your account (with your password; not as the only admin), and, in the player selection of a new game, guests with the ✕ next to them. Finished games stay for the others; the deleted player is shown there as "Deleted player".

During the game you see the average, hit rate or marks per round and a small statistic for every player. The history shows every visit with its darts and how long each leg and set took; at the end you see how long the game (or the tournament) lasted. Under "Statistics" you find your values and those of your guest players over all finished games, and – for darts the camera saw – a heatmap of where your darts land on the board; the tabs above narrow both down to one game mode. A game counts once its result is final (see above). After a game you can give the other players a thumb up or down; others see the share of thumbs up in the list of open games (from three players on, each counts once). That list also shows how well each player plays the game's mode lately, so you find opponents of about your strength: the 3-dart average in X01, the hit rate in Around the Clock and segment training, the marks per round in Cricket, over their last 20 finished games of it ("new" with fewer than 3). The filter "Strength: About mine" shows only the games of players about as strong as you, and "Quick match" finds an opponent by itself: you join a game that waits or wait for one yourself; the longer it takes, the bigger the difference may be (X01 501 double out, Around the Clock with the bull at the end, segment training with Inner, Outer, Double, Triple and 20 hits, or Cricket, one leg, a minute per turn). The list only shows games and tournaments one of whose players has been online in the last 5 minutes, so you don't join one whose players went away; it shows again once they are back. The statistics also show how often you left a running game or tournament yourself.

Under **Statistics → Target training**, you'll find how often you hit what you aimed at in Segment training and Around the Clock. For example, a single while aiming at a double counts as a missed double. Choose a game type to see its wins and best leg separately.

Under "Boards" you can create your dartboards (e.g. basement, club) and select them when starting a game; the board you used last is preselected. To have darts detected automatically, see [playing with cameras](../../README.md#playing-with-cameras).
