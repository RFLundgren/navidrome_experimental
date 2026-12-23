<p align="center">
    <img src=".github/screenshots/ss-banner.png" alt="navidrome-experimental: Navidrome, plus podcasts, folders, AI playlists and more">
</p>

<a href="https://www.navidrome.org"><img src="resources/logo-192x192.png" alt="Navidrome logo" title="navidrome" align="right" height="60px" /></a>

# Navidrome Music Server &nbsp;[![Tweet](https://img.shields.io/twitter/url/http/shields.io.svg?style=social)](https://twitter.com/intent/tweet?text=Tired%20of%20paying%20for%20music%20subscriptions%2C%20and%20not%20finding%20what%20you%20really%20like%3F%20Roll%20your%20own%20streaming%20service%21&url=https://navidrome.org&via=navidrome)

[![Build](https://img.shields.io/github/actions/workflow/status/RFLundgren/navidrome_experimental/pipeline.yml?branch=master&logo=github&style=flat-square)](https://github.com/RFLundgren/navidrome_experimental/actions)
[![Docker Image](https://img.shields.io/badge/ghcr.io-navidrome__experimental-blue?logo=docker&style=flat-square)](https://github.com/RFLundgren/navidrome_experimental/pkgs/container/navidrome_experimental)
[![Dev Chat](https://img.shields.io/discord/671335427726114836?logo=discord&label=discord&style=flat-square)](https://discord.gg/xh7j7yF)
[![Subreddit](https://img.shields.io/reddit/subreddit-subscribers/navidrome?logo=reddit&label=/r/navidrome&style=flat-square)](https://www.reddit.com/r/navidrome/)
[![Contributor Covenant](https://img.shields.io/badge/Contributor%20Covenant-v2.0-ff69b4.svg?style=flat-square)](CODE_OF_CONDUCT.md)

Navidrome is an open source web-based music collection server and streamer. It gives you freedom to listen to your
music collection from any browser or mobile device. It's like your personal Spotify!

## About This Fork

Navidrome is already the best self-hosted alternative to Spotify for your music library. **navidrome-experimental**
is the same server with a lot added on top: podcasts, physical folder browsing, AI-assisted tagging and playlists,
a point-and-click smart playlist editor, playlist groups, genre tools, audio quality badges, a lyrics panel with
search by lyric line, radio logos, live gigs, new release news, handing music from one device to another and more.
Everything is built on the same Subsonic API your apps already use, so there is no second server, no separate sync and
no separate account.

**Jump to:** [Everything this fork adds](#everything-this-fork-adds-over-navidrome) ·
[What's new](#in-develop-but-not-yet-in-stable) · [Plugins and apps](#companion-plugins-and-apps) ·
[Install](#getting-navidrome-experimental) · [Settings](#settings-this-fork-adds) ·
[API for app developers](#api-additions-for-app-developers)

Everything else works exactly like upstream Navidrome: same installation, same configuration, same Subsonic
compatibility, same plugin system. This fork only adds to it.

### Stable or develop?

Two image tags are published. Pick one:

| | `:stable` | `:develop` |
|---|---|---|
| What it is | The newest [tagged release](https://github.com/RFLundgren/navidrome_experimental/releases), currently `v0.65.0-experimental.1` | The tip of `master`, built after every merged change |
| Updated | Only when a new release is cut | Within minutes of a merge |
| Based on | [Navidrome v0.65.0](https://github.com/navidrome/navidrome/releases/tag/v0.65.0) | [Navidrome v0.65.0](https://github.com/navidrome/navidrome/releases/tag/v0.65.0) |
| Fork features | Everything in the table below marked **stable** | Everything in the table below, including features marked **develop** |
| Best for | Most people | Anyone who wants new features and fixes first, and doesn't mind the odd rough edge |

Both tags have the same upstream base. `:develop` is simply `:stable` plus the changes merged since the last release.
Back up your `/data` folder before switching, and especially before moving from `:develop` back to `:stable`:
`:develop` may have upgraded your database in ways an older release doesn't know about.

### In develop but not yet in stable

Everything merged since `v0.65.0-experimental.1`.

**New features**

- **Smart playlist editor.** Build smart playlists by clicking, with a live preview, instead of writing `.nsp` files.
  See [below](#smart-playlist-editor-experimental).
- **Find by Lyrics.** Find a song by a line you remember. See [below](#lyrics-panel-experimental).
- **Word-by-word lyrics** in the web player, when the lyrics have a time for every word.
- **Cirque Connect.** Carry on listening on another device, or control one device from another.
  See [below](#cirque-connect-experimental).
- **Playlist Groups.** Put playlists into named groups (AI Moods, Queues, Road trips...) and browse them as
  collapsible folders in the sidebar. See [below](#playlist-groups-experimental).
- **Live Gigs page**, and upcoming gigs on artist pages, from the Live Gigs plugin.
  See [below](#live-gigs-experimental).
- **Latest on artist pages:** new and announced releases, and who joined or left the band, from the New Releases
  plugin. See [below](#latest-releases-and-lineup-changes-experimental).
- **Grid and list views for Artists, Radio and Podcasts**, like the Albums page already has.
  See [below](#grid-and-list-views-experimental).
- **Radio station logos.** Stations without an uploaded image get their logo looked up for you.
  See [below](#radio-station-logos-experimental).
- **Step-by-step help in the app.** *Fork Features* in the user menu now has searchable instructions for every fork
  feature and plugin. See [below](#built-in-help).

**For apps and plugins**

- New OpenSubsonic extensions: `smartPlaylists`, `playlistGroups`, `cirqueConnect` and `lyricsSearch`.
  See [API additions](#api-additions-for-app-developers).
- `getSongsByUserTag.view` can return a random sample or a page of a big tag. This is what lets
  [AI Mood Playlists](#companion-plugins-and-apps) work on libraries with tens of thousands of tagged songs.
- `getAllUserTags.view` and `getAllMyTags.view` can return song and album counts.

**Fixes**

- Podcast channels without an uploaded image get their cover from the feed again.
- Podcast lists and `getPodcasts` no longer fail with a database error for users who aren't admins.
- The **My download settings** box is back on a podcast's page.
- The top podcasts chart is cached for six hours, and the last good one is shown when Apple doesn't answer.
- Plugin responses are no longer silently cut off. The limit is now 32 MiB, can be changed, and going over it is an
  error.
- Plugins that pause between requests, or before a retry, now really wait. Before, every pause ended at once.

### Everything this fork adds over Navidrome

| Area | What you get | Release |
|---|---|---|
| 🎙️ **Podcasts** | Search or browse top charts, subscribe from an RSS feed, stream or download, per-subscription retention, listened tracking, resume position, real "played" detection. [Details](#podcast-support-experimental) | stable |
| 🎙️ **Podcast covers from the feed** | A channel with no uploaded image gets the cover the feed itself provides. [Details](#radio-station-logos-experimental) | **develop** |
| 📁 **Physical folder browsing** | Browse the library as it sits on disk, play, shuffle, add to playlist or download a whole folder tree, pin a folder as a self-updating playlist, "Show in Folder", folder browsing for Subsonic apps. [Details](#physical-folder-browsing-experimental) | stable |
| 🏷️ **My Tags** | Free-form personal labels on any song, private to your account, with a tag filter, bulk add to playlist and smart-playlist criteria. [Details](#user-defined-song-tagging-experimental) | stable |
| 🤖 **AI Tags** | Shared, plugin-written genre/mood/language tags, shown in their own column and usable for filtering and smart playlists. [Details](#user-defined-song-tagging-experimental) | stable |
| 🏷️ **AI Genre, AI Mood and My Tags dashboards** | Chip-grid pages built from your tags, each with albums, top songs, recently added, Shuffle and Create Playlist. [Details](#ai-genre--ai-mood--my-tags-dashboards-experimental) | stable |
| 🎼 **Genre exploration** | A real sidebar entry with a coloured dashboard, a page per genre, shuffle, and one-click playlists without duplicates or skipped songs. [Details](#genre-exploration-experimental) | stable |
| 🔗 **Genre merging** | Collapse "Hip-Hop", "Hip Hop" and "HipHop" into one genre, applied at scan time so every Subsonic app sees it. [Details](#genre-merging-experimental) | stable |
| 🎚️ **Audio quality badges** | Colour-coded resolution (CD, 24-bit, hi-res, DSD) on tracks and albums, and a `qualityTier` field for Subsonic apps. [Details](#audio-quality-badges-experimental) | stable |
| 🎤 **Lyrics panel** | The whole song's lyrics in the web player, scrolling along with timed lyrics. Click a line to jump to it. [Details](#lyrics-panel-experimental) | stable |
| 🎤 **Word-by-word lyrics** | Words light up as they are sung, when the lyrics have a time for every word. [Details](#lyrics-panel-experimental) | **develop** |
| 🔎 **Find by Lyrics** | Find a song by a line you remember, even with a few wrong words. [Details](#lyrics-panel-experimental) | **develop** |
| ⏭️ **Skip disliked songs** | Flag a song once and the player passes over it everywhere, without deleting it. [Details](#skip--auto-pass-disliked-songs-experimental) | stable |
| 🧠 **Smart playlist editor** | Build and edit smart playlists in the web UI with point-and-click rules, groups, sort and limit, and a live preview of the matching songs, instead of writing `.nsp` files. [Details](#smart-playlist-editor-experimental) | **develop** |
| 🗂️ **Playlist Groups** | Put playlists into named groups and browse them as collapsible sidebar folders. Other Subsonic apps still see ordinary playlists. [Details](#playlist-groups-experimental) | **develop** |
| 🔲 **Grid and list views** | Artists, Radio and Podcasts get the same grid/list switch as Albums. [Details](#grid-and-list-views-experimental) | **develop** |
| 📻 **Radio station logos** | Missing logos looked up from the Radio Browser directory or the station's home page, with a "Refresh image" button. [Details](#radio-station-logos-experimental) | **develop** |
| 📲 **Cirque Connect** | Carry on listening on another device from the same second, send music to it, or use one device as the remote for another. For Cirque and any app that adds support. [Details](#cirque-connect-experimental) | **develop** |
| 🎫 **Live Gigs** | A page of upcoming gigs by your artists, near home, by country or anywhere, plus gigs on artist pages. Needs the Live Gigs plugin. [Details](#live-gigs-experimental) | **develop** |
| 🆕 **Latest releases and lineup changes** | New and announced releases on artist pages, and who joined or left the band. Needs the New Releases plugin. [Details](#latest-releases-and-lineup-changes-experimental) | **develop** |
| 👁️ **Show or hide each page** | Every extra sidebar page has its own switch in your Personal settings. [Details](#show-or-hide-each-page) | stable |
| ❓ **Built-in help** | *Fork Features* in the user menu: searchable, step-by-step instructions for every fork feature and plugin. The step-by-step version is **develop**. [Details](#built-in-help) | stable |
| 🔐 **Admin-controlled feature access** | An admin can switch Folders, AI Tags, My Tags or Podcasts off for any single user. [Details](#admin-controlled-feature-access-experimental) | stable |
| 📡 **Scrobble attribution** | Which client, source, origin and playback mode every play came from, passed to plugins too. [Details](#enhanced-scrobble-attribution-pulse-integration) | stable |
| 🎙️📡 **Podcast plays to plugins** | A `PodcastScrobbler` plugin capability, and `scrobble.view` reporting for podcast episodes. [Details](#enhanced-scrobble-attribution-pulse-integration) | stable |
| 🔘 **On-demand plugin actions** | A plugin can add buttons such as "Test Model" or "Rebuild Now" to its own config page. [Details](#on-demand-plugin-actions-experimental) | stable |
| 🔌 **Tag API for plugins** | `setUserTag`, `getUserTags`, `getAllUserTags`, `getSongsByUserTag`, `removeUserTag`, plus read-only My Tag endpoints for apps. [Details](#-a-plugin-facing-api-with-source-built-in) | stable |
| 🔌 **Paged tag reads and tag counts** | `count`, `offset`, `random` and `totalCount` on `getSongsByUserTag`, `withCounts` on the tag lists, and plugin HTTP responses that fail loudly instead of being cut short. [Details](#-a-plugin-facing-api-with-source-built-in) | **develop** |
| 🧩 **OpenSubsonic extensions** | `smartPlaylists`, `playlistGroups`, `cirqueConnect` and `lyricsSearch`, each documented for app developers. [Details](#api-additions-for-app-developers) | **develop** |
| 🛡️ **Safer podcast feeds** | Feed, episode and cover addresses can only reach public internet hosts, unless you allow your own network. [Details](#podcast-support-experimental) | stable |
| ⬆️ **Upgrade from official Navidrome** | Keep your `/data` volume and switch the image; databases from official 0.65.0 or older are upgraded in place. [Details](#getting-navidrome-experimental) | stable |

Several of these were first asked for upstream, in
[navidrome/navidrome discussions](https://github.com/navidrome/navidrome/discussions/4823) such as
[#4823](https://github.com/navidrome/navidrome/discussions/4823),
[#3899](https://github.com/navidrome/navidrome/discussions/3899),
[#2631](https://github.com/navidrome/navidrome/discussions/2631),
[#4249](https://github.com/navidrome/navidrome/discussions/4249) and
[#4656](https://github.com/navidrome/navidrome/discussions/4656).

### Companion plugins and apps

Most of the AI features are plugins that live in their own repositories. Plugins are installed the normal Navidrome
way: download the `.ndp` file from the plugin's releases page, put it in your plugins folder (or upload it on the
Plugins page), then enable it and fill in its settings.

| Project | What it does | Needs this fork? | Latest |
|---|---|---|---|
| [**AI Auto-Tagging**](https://github.com/RFLundgren/AI-auto-tagging-plugin) | Classifies every track by genre, mood and language with an AI provider (Anthropic, OpenAI or Gemini) and writes the results as AI Tags. A track is only ever classified once. Has an editable vocabulary, a **Test Model** button, and bulk remove and force re-tag actions. | **Yes** | v0.2.0 |
| [**AI Mood Playlists**](https://github.com/RFLundgren/AI-Mood-Playlists-Plugin) | Builds and keeps up to date one playlist per AI genre or mood tag, plus your own combination playlists. Caps tracks per artist, has a **Rebuild Now** action, samples very large tags instead of downloading them whole, and files new playlists in [playlist groups](#playlist-groups-experimental) (`AI Moods`, `AI Genres`). | **Yes**, plus AI Auto-Tagging | [v0.4.1](https://github.com/RFLundgren/AI-Mood-Playlists-Plugin/releases/tag/v0.4.1) |
| [**AI Daily Mixes**](https://github.com/RFLundgren/AI_Daily_Mixes_Plugin) | Spotify-style mixes saved as ordinary playlists: Daily Mix 1-4, Discover, On Repeat, Forgotten Favourites, Time Capsule and one mix per mood. Built from your play history and optionally ListenBrainz or Last.fm. New mixes are filed in a `Daily Mixes` [playlist group](#playlist-groups-experimental). | Only for the mood mixes | v0.4.0 |
| [**Pulse**](https://github.com/RFLundgren/pulse) | Weekly, monthly and yearly listening recaps, like a Spotify Wrapped: top artists, tracks, genres, moods, streaks, sessions and podcast listening. Uses the play attribution this fork adds. | **Yes** | v1.5.0 |
| [**New Releases**](https://github.com/RFLundgren/navidrome-new-releases) | Checks MusicBrainz once a week for the albums and EPs of every artist in your library, and gives each user a "Missing albums" list and a "New from your artists" list of recent and announced releases. Since v0.2.0 it also lists who joined or left your bands. Cirque shows all of it, and artist pages in the web interface show the latest releases and lineup changes. Needs artists tagged with MusicBrainz IDs. | A build with plugin task queues and actions, such as `develop` | [v0.2.1](https://github.com/RFLundgren/navidrome-new-releases/releases/tag/v0.2.1) |
| [**Live Gigs**](https://github.com/RFLundgren/navidrome-live-gigs) | Finds upcoming gigs by the artists in your library, near you, in your country or on tour anywhere, using concert data from JamBase. The web interface gets a Live Gigs page and shows upcoming gigs on artist pages. Needs artists tagged with MusicBrainz IDs and a free JamBase API key. | A build with plugin task queues and actions, such as `develop` | [v0.2.0](https://github.com/RFLundgren/navidrome-live-gigs/releases/tag/v0.2.0) |
| [**Cirque**](https://github.com/RFLundgren/Cirque_Release) | A native Android player for Navidrome (phone, tablet, Android Auto and Android TV) with bit-perfect USB DAC playback, Chromecast, downloads and playback of the phone's own music files. It shows Pulse recaps and uses this fork's tags, playlist groups, smart playlist editor, lyrics search, Cirque Connect with remote control, and the New Releases and Live Gigs plugins. Closed source, APK on the releases repo. | No, but some features need it | [0.1.220](https://github.com/RFLundgren/Cirque_Release/releases/tag/v0.1.220) |
| [**Cirque Desktop**](https://github.com/RFLundgren/Cirque_Desktop_Release) | The Windows version of Cirque (x64 and ARM64) with exclusive bit-perfect output, Chromecast, playback of music files on the PC, and the same fork and plugin features as Cirque. Closed source, installers on the releases repo. | No, but some features need it | [1.0.44](https://github.com/RFLundgren/Cirque_Desktop_Release/releases/tag/v1.0.44) |
| [**Kikusan**](https://github.com/RFLundgren/kikusan) | Search and download music from YouTube Music and other sources, with lyrics, then hand it to Navidrome. A maintained fork of an archived project. | No | see repo |

The AI plugins work together: **AI Auto-Tagging** writes the tags, **AI Mood Playlists** and **AI Daily Mixes** turn them
into playlists, and the **AI Genre / AI Mood** dashboards in this fork let you browse them.

**What they produce.** AI Mood Playlists fills your playlist list with one playlist per genre or mood:

<p align="left">
    <img width="800" src=".github/screenshots/ss-mood-playlists.png" alt="The Playlists page listing generated playlists such as Custom Ambient, Custom Blues and Custom Celtic, with the fork's sidebar entries (AI Genres, AI Moods, My Tags, Radios, Podcasts) on the left">
</p>

AI Daily Mixes adds Daily Mix 1-4, Discover and On Repeat:

<p align="left">
    <img width="700" src=".github/screenshots/ss-daily-mixes.png" alt="Playlists named Mix · Daily Mix 1 to 4, Mix · Discover and Mix · On Repeat, each with a cover mosaic">
</p>

Pulse turns your listening into a recap, shown here in Cirque on Windows:

<p align="left">
    <img width="700" src=".github/screenshots/ss-pulse-recap.png" alt="A weekly Pulse recap with listening time, plays, artists, albums, streak, sessions, top artists and top tracks">
</p>

Kept in sync with upstream: both `:stable` and `:develop` are currently based on
[Navidrome v0.65.0](https://github.com/navidrome/navidrome/releases/tag/v0.65.0), merged in directly rather than
maintained as a standalone patch set. Syncs happen periodically, not on a fixed schedule. This fork's own tagged
checkpoints (for example `v0.65.0-experimental.1`) are on the
[releases page](https://github.com/RFLundgren/navidrome_experimental/releases), each pinning an exact upstream baseline
plus the fork-specific fixes it includes.

### What's new in v0.65.0-experimental.1

This release brings the fork up to upstream Navidrome 0.65.0, with every fork feature carried over. The full list is in
[upstream's release notes](https://github.com/navidrome/navidrome/releases/tag/v0.65.0). The parts you're most likely
to notice:

- **Security fixes.** Upstream fixed ten reported vulnerabilities in 0.65.0, so this is worth updating to.
- **API key sign-in for apps.** Each player can have its own revocable key (OpenSubsonic API key authentication),
  so a client doesn't need your password.
- **Per-library grouping settings.** Each library can choose how albums and tracks are grouped (Persistent ID),
  from its edit screen, without re-tagging.
- **New look and settings.** Three new themes (Solarized Light, Solarized Dark and Cave), a Date Format setting under
  Personal, a volume control on shared-album pages, and reworked player and library edit screens.
- **Plugins.** Plugins can now work with large files and HTTP bodies in streams, so memory stays flat.
- **Folder cards show their contents.** In the Folders view, each folder card now says how many subfolders and songs
  it holds, e.g. `3 Folders · 12 Songs`.

Behaviour changes to be aware of (these come from upstream):

- **Last.fm is no longer a default metadata agent.** The default `ND_AGENTS` is now `deezer,listenbrainz`. Last.fm
  scrobbling is not affected. If your API key still has metadata access and you want it, add `lastfm` back to
  `ND_AGENTS`.
- **Recently Added now uses the time Navidrome first found an album** instead of the oldest file date. The new
  `ND_RECENTLYADDEDBY` option (`scan`, `birth` or `modtime`) changes this.
- **New libraries group albums slightly differently.** The default album Persistent ID no longer includes the release
  date, so albums mixing M4A/WMA and MP3/FLAC files are no longer split in two. Existing libraries keep their old
  setting, so their album IDs don't change.
- **Movement number and count** are read from more tag types, but existing files only get them after a full scan.

### Getting navidrome-experimental

This isn't in the official Navidrome image — you'll need to pull this fork's image specifically. Two tags are
published:

- `:stable` — the newest [tagged release](https://github.com/RFLundgren/navidrome_experimental/releases). Updated
  only when a new checkpoint is cut, not on every commit. **Recommended for most people.**
- `:develop` — tracks the tip of `master` directly. Gets fixes sooner, but may occasionally be in flux mid-fix.

Docker Compose, using the recommended `:stable` tag:

```yaml
services:
  navidrome:
    image: ghcr.io/rflundgren/navidrome_experimental:stable
    container_name: navidrome
    ports:
      - "4533:4533"
    restart: unless-stopped
    environment:
      ND_SCANSCHEDULE: 1h
      ND_LOGLEVEL: info
      ND_SESSIONTIMEOUT: 24h
    volumes:
      - "./data:/data"
      - "/path/to/your/music:/music:ro"
```

Already running official Navidrome? From **version 0.65.0 or older**, point your existing `docker-compose.yml` at
`ghcr.io/rflundgren/navidrome_experimental:stable`, keep your `/data` volume, and run
`docker compose pull && docker compose up -d`. You need `v0.65.0-experimental.1` or newer of this fork for a 0.65.0
database; `v0.64.2-experimental.2` or newer is enough for 0.64.2 or older.

> A database from an official version **newer than 0.65.0** is refused (the server won't start and leaves it as it
> was), until this fork catches up with that version.

Back up your `/data` folder before switching or updating. Database upgrades can't easily be undone.

For everything else — configuration options, reverse proxy setup, environment variables, building from source — the
[Documentation](#documentation) section below and [project's website](https://www.navidrome.org/docs/) apply exactly
as they do for upstream Navidrome.

__Any feedback is welcome!__ Found a bug or have a feature idea specific to this fork?
File it on [this fork's issue tracker](https://github.com/RFLundgren/navidrome_experimental/issues) — please don't
report fork-specific issues upstream. For anything about Navidrome itself, the upstream project welcomes
[GitHub issues](https://github.com/navidrome/navidrome/issues) or discussion in their
[Subreddit](https://www.reddit.com/r/navidrome/). If you want to contribute to the upstream project in any other way 
([ui/backend dev](https://www.navidrome.org/docs/developers/), 
[translations](https://www.navidrome.org/docs/developers/translations/), 
[themes](https://www.navidrome.org/docs/developers/creating-themes)), please join the chat in their 
[Discord server](https://discord.gg/xh7j7yF). 

## Installation

For this fork specifically, see [Getting navidrome-experimental](#getting-navidrome-experimental) above. For
general installation concepts (reverse proxies, environment variables, building from source, etc.) that apply the
same way here as upstream, see instructions on the [project's website](https://www.navidrome.org/docs/installation/).

## Features
 
 - Handles very **large music collections**
 - Streams virtually **any audio format** available
 - Reads and uses all your beautifully curated **metadata**
 - Great support for **compilations** (Various Artists albums) and **box sets** (multi-disc albums)
 - **Multi-user**, each user has their own play counts, playlists, favourites, etc...
 - Very **low resource usage**
 - **Multi-platform**, runs on macOS, Linux and Windows. **Docker** images are also provided
 - Ready to use binaries for all major platforms, including **Raspberry Pi**
 - Automatically **monitors your library** for changes, importing new files and reloading new metadata 
 - Supports **lyrics** from sidecar .ttml, .yaml/.yml Lyricsfile, .elrc, .lrc, .srt, .txt files and embedded TTML, Enhanced LRC, LRC, SRT, and plain-text tags (via `lyricspriority`)
 - **Themeable**, modern and responsive **Web interface** based on [Material UI](https://material-ui.com)
 - **Compatible** with all Subsonic/Madsonic/Airsonic [clients](https://www.navidrome.org/docs/overview/#apps)
 - **Transcoding** on the fly. Can be set per user/player. **Opus encoding is supported**
 - Translated to **various languages**

## Podcast Support (Experimental)

Most self-hosted music servers treat podcasts as an afterthought, if they support them at all — usually meaning a
separate app, a separate sync, or no real download management. This fork builds podcasts as a first-class feature
on the same server, through the real Subsonic API spec's podcast endpoints — not a Navidrome-only extension. Any
client that has implemented that part of the spec gets full support with no server-specific hacks needed. Whether
your particular client shows a podcasts tab at all comes down to that client's own developers — spec coverage
varies a lot across the Subsonic app ecosystem, so check what your client actually supports before assuming.

<p align="left">
    <img width="800" src=".github/screenshots/ss-podcast-episodes.png" alt="Podcast channel with episode list, showing download status and listened tracking">
</p>

### 🔍 Discover shows without hunting for RSS URLs
Search by name, or browse live, region-specific top charts to see what's actually trending where you are — pasting
in a feed URL directly still works too, if you already know exactly what you want.

### ▶️ Stream instantly, or keep it forever — your call, per show
Every subscription gets its own download policy: **stream-only** (nothing touches your disk — episodes proxy
through the server on demand, so any client can play them without ever knowing the source URL), **auto-download
new episodes** as they publish, or **backfill and download the entire back catalog**.

<p align="left">
    <img width="800" src=".github/screenshots/ss-podcast-subscriptions.png" alt="Podcast subscriptions list, showing status and download policy per channel">
</p>

### 👥 Subscribe to any show — the feed itself is shared, your list isn't
Any user can subscribe to a podcast, not just admins. The underlying feed is shared infrastructure — a show is only
ever fetched and refreshed once no matter how many people on your server subscribe to it — but everything else is
personal: your own download policy, your own retention limits, and your own "downloaded" list. If another
subscriber already downloaded an episode, your download click resolves instantly from that existing file instead
of fetching it again, and it only shows up in *your* list once you actually ask for it — subscribing to a channel
someone else already downloaded episodes for doesn't silently dump their whole back catalog into your own list.
Unsubscribing removes just your own subscription; the shared feed and its files stick around as long as anyone
else is still subscribed, and clean up automatically once the last subscriber leaves.

### ⏰ Automatic refresh isn't on by default — you turn it on
Checking subscribed feeds for new episodes runs on a schedule you configure, not automatically out of the box. Set
`ND_PODCASTS_SCHEDULE` (or `Podcasts.Schedule` in a config file) to a cron expression or an `@every` duration — same
syntax and format as `ND_SCANSCHEDULE` (e.g. `@every 1h`). Leave it unset (or `"0"`) and periodic checking stays off
— a brand-new subscription still gets one immediate refresh the moment you add it, but nothing checks for new
episodes on existing subscriptions after that until you set this. Retention cleanup (below) rides along on this same
schedule, so it's worth setting even if picking up new episodes quickly isn't a priority for you. Don't want to wait
for the schedule (or haven't set one)? Open any subscribed show's page and hit **Refresh Now** to check that one feed
immediately — available to any subscriber, not just admins.

### 💾 Never worry about disk space
Set retention per subscription — yours, specifically — by episode count, age, or total storage, and let
oldest-downloaded-first cleanup run automatically on the same schedule as feed refreshes. Because retention is
per-subscriber, two different people subscribed to the same show can keep completely different amounts of it
downloaded. A file is only actually deleted from disk once no subscriber anywhere still wants it — clearing your
own retention limit never yanks an episode out from under someone else who's still keeping it. Add an episode to a
playlist and it's automatically protected from cleanup — retention will never quietly delete something you're
actively queued up to listen to.

### 🎵 Episodes are real library citizens, not a bolted-on side feature
Downloaded episodes slot into regular playlists right alongside your music — reorder them, mix songs and episodes
in the same playlist, export it like any other. A checkmark shows which episodes you've already listened to,
tracked independently per user on multi-user servers — click it to mark (or unmark) an episode as listened
yourself, for whenever you downloaded it and listened somewhere else entirely.

### ⏯️ Resume where you left off, and "played" that actually means it
Position tracking reuses the exact same Subsonic bookmark mechanism (`createBookmark.view`/`getBookmarks.view`/
`deleteBookmark.view`) that already works for songs — any client that already supports bookmarks gets episode
resume support for free, no fork-specific endpoint required. And "played" finally means something: instead of
firing the instant a stream starts, an episode is only marked played once you've actually reached roughly 90% of
it, matching how real podcast apps treat completion instead of crediting a few seconds of accidental playback. A
client can also report a play with `scrobble.view`, for example for a downloaded episode heard offline; only the
first play of an episode counts. The
explicit listened/unlistened toggle above still works independent of position at any time, and OpenSubsonic clients
get a `played` timestamp field on every episode reflecting exactly when that happened.

### 🔌 Real Subsonic API coverage, not a partial implementation
`getPodcasts`, `getNewestPodcasts`, `createPodcastChannel`, `refreshPodcasts`, `deletePodcastChannel`/
`deletePodcastEpisode` and `downloadPodcastEpisode` are all real, spec-compliant endpoints.
`markPodcastEpisodeListened`/`markPodcastEpisodeUnlistened` are this fork's own additions. In the Subsonic API,
subscribing, refreshing, downloading and deleting need an admin account; in the web UI any user can do them for their
own subscriptions. A client still needs its own UI to call them (subscribing, browsing episodes,
etc. are new surface area, not something existing song-browsing screens do for free). Where it *does* piggyback on
what's already there: once a client has an episode's ID, streaming and downloading it go through the exact same
`stream.view`/`download.view` endpoints it already uses for songs — no separate playback path to build, and
`createBookmark.view`/`getBookmarks.view`/`deleteBookmark.view` now work for episodes the same way, which is what
powers resume position above.

### 🛡️ Feeds can't reach your private network
Feed, episode and cover art addresses come from outside your server, so Navidrome only fetches them from public
internet addresses. If you host a feed yourself (on your LAN, the same machine, or a Tailscale network), set
`ND_PODCASTS_ALLOWPRIVATENETWORKS=true` (or `Podcasts.AllowPrivateNetworks` in a config file).

### 📈 Top charts that keep working
Each country's chart is remembered for six hours. If Apple's chart service doesn't answer, you see the last good chart
instead of an error.

### 🎛️ Fine-grained control
Personal toggle to hide the Podcasts section from your own sidebar if you don't use it (same mechanism as the
Folder view toggle below) — and every download/retention setting above is per-subscription, so a daily news show
and a sprawling back catalog can be managed completely differently, even by two different people subscribed to the
exact same feed on the same server. An admin can also revoke a specific user's access to Podcasts entirely — see
[Admin-Controlled Feature Access](#admin-controlled-feature-access-experimental) below.

<p align="left">
    <img width="800" src=".github/screenshots/ss-personal-settings.png" alt="Personal settings, showing the Show Folder View and Show Podcasts toggles">
</p>

Full design writeup, including what's still on the roadmap (a cross-channel "up next" queue, OPML import/export),
see [PODCAST_PLAN.md](PODCAST_PLAN.md).

## Physical Folder Browsing (Experimental)

If you've spent years curating a folder structure by hand — by label, by era, by mood, by whatever system makes
sense to you — metadata-only browsing throws all of that away. This fork adds a complete second way to navigate
your library: exactly as it sits on disk, breadcrumbs and all, with every action a metadata-based view gives you
plus a few it doesn't.

<p align="left">
    <img width="800" src=".github/screenshots/ss-folder-browse.png" alt="Folder browser at an album, showing the breadcrumb trail, folder-wide action toolbar, and per-song context menu">
</p>

### 🗂️ Browse it exactly how you built it
Hierarchical navigation with working breadcrumbs at every depth, tested past 500+ items per level. Folders get the
same visual treatment as albums — thumbnails (automatically composited from the first four albums found inside, so
even a folder full of subfolders looks right), a Grid/List view toggle, and empty sections hidden automatically
rather than cluttering the view. Each folder card also says what's inside it — its direct subfolders and songs, for
example `3 Folders · 12 Songs`.

### 💿 Album folders open as albums
A folder that holds the songs of a single album opens as that album's page, with the folder trail still above it.
Folders with a mix of albums, or with more music further down, show the usual folder and song lists.

### 🎤 Artist folders and phone apps
A folder named after an artist whose music is inside it shows that artist's picture and biography. All your
libraries are listed at the top level.

Subsonic apps can browse your disk folders too. This is off by default, because it replaces the artist list those
apps get from `getIndexes`. Turn it on with `ND_SUBSONIC_FOLDERBROWSING=true`. With thousands of top-level
folders, that first list can take several seconds to load.

*Contributed by [EvilDragon](https://github.com/EvilDragon), building on work by Patrik Wallström.*

### ⚡ Act on a whole folder tree at once
Play All, Shuffle, or Add to Playlist for an entire folder hierarchy — subfolders included — in a single click. No
more selecting every track by hand when you just want to queue up an entire artist's directory or a whole era of
your collection.

### 📦 Take it with you
Download a folder and everything under it as a ZIP archive from the toolbar above its songs, generated on-the-fly
from your existing library — perfect for backups or handing a chunk of your collection to someone else.

### 🔎 Search that stays where you are
Search boxes inside a folder filter its subfolders by name and its songs by title — find something without losing
your place in a large hierarchy.

### 📌 Folders that stay in sync, automatically
"Pin" any physical folder as a Navidrome playlist (from its ⋮ menu), and it updates itself as files are added to or removed from that
folder on disk during the next library scan. Set it up once and it stays accurate forever — no manual re-adding.

### 🧭 Jump straight to where a file lives
A "Show in Folder" action on any song or album jumps you directly to its exact physical location — useful for
tracking down duplicates, checking tag consistency, or just satisfying curiosity about where something actually
lives.

For the full history of what's shipped and what's planned, see
[navidrome-folder-roadmap.md](navidrome-folder-roadmap.md).

## User-Defined Song Tagging (Experimental)

Genre, mood, and grouping tags come from your files' embedded metadata — useful, but fixed, and shared across
everyone on the server. This fork adds a second kind of tag: ones stored per-user, entirely separate from file
metadata, and private to your own account even when other people share the same library. There are two distinct
sources of these tags, kept deliberately separate so they never get mixed up: **My Tags**, which you create by
hand, and **AI Tags**, which the companion [AI Auto-Tagging](https://github.com/RFLundgren/AI-auto-tagging-plugin)
plugin writes automatically. Both live in the same underlying storage, but each has its own column in the Songs
list, and only My Tags are editable from the song context menu.

<p align="left">
    <img width="800" src=".github/screenshots/ss-tags-context-menu.png" alt="Song context menu showing the new Tags option, alongside Add to Playlist, Share, and other actions">
</p>

### 🏷️ My Tags: tag anything, however you want
Apply your own free-form labels to any song from its ⋮ menu ("Tags") — "workout," "background music for
writing," whatever makes sense to you. A tag doesn't need to be created ahead of time; typing a new name and
applying it is enough, and it becomes a reusable option for every other song from that point on.

<p align="left">
    <img width="500" src=".github/screenshots/ss-tags-dialog.png" alt="Tags dialog, opened from a song's context menu">
</p>

**This dialog only shows and edits My Tags — AI Tags never appear here, and can't be toggled on/off per-track from
this UI.** If a song already has AI-written tags, opening "Tags" on it won't show them; you'll only see (and
be able to add to) your own hand-added tags. That's intentional, not a bug: AI Tags are meant to be managed
entirely by the plugin's own classification runs, not spot-edited per song — see the next section.

### 🤖 AI Tags: written automatically by a plugin, not edited by hand
If you've installed [AI Auto-Tagging](https://github.com/RFLundgren/AI-auto-tagging-plugin) on an admin account,
it classifies tracks by genre/mood/language using an AI provider and writes the results here, shared for every
user who has AI Tags visibility. These show up in their own **AI Tags** column in the Songs list (a separate
column from **My Tags** — both are off by default; turn them on via the column-visibility menu in the Songs list
toolbar). To change *which words* the AI is allowed to use (e.g. add
"trance" to the genre list, or remove moods you don't care about), edit that plugin's **Genre Vocabulary**/**Mood
Vocabulary** config fields — not anything in this UI. There is currently no button in this UI to manually add or
remove an individual AI Tag on a song; that's a deliberate scope boundary, not a missing feature — AI Tags are
meant to reflect what the classifier actually decided, not be hand-edited afterward. If you disagree with a
specific AI-assigned tag, the supported path is a **My Tag** of your own alongside it, not editing the AI Tag
itself.

### 🔒 My Tags stay private — AI Tags are shared library data
My Tags are scoped entirely to your own account: two people tagging songs on the same shared library never see
each other's My Tags, and there's no admin-managed or global My Tags list to work around. AI Tags work
differently, by design — a tag written by *any* admin account's AI Auto-Tagging run is shared library data,
visible to every user who has access to it, the same way genre/mood metadata from your files already is. This
means one admin sets up and runs AI Auto-Tagging once for the whole server, instead of every individual user
needing their own separate classification pass over the same library. Whether a given user can see AI Tags at all
(and independently, whether they can see My Tags, Folders, or Podcasts) is controlled per-user by an admin — see
[Admin-Controlled Feature Access](#admin-controlled-feature-access-experimental) below.

### 🎯 Filter and bulk-add in one action
A "Tag" filter on the song list narrows to everything carrying a given tag name (matching either My Tags or AI
Tags — it's not source-specific), and the "Bind by Tag" button adds every matching song to a playlist in one
click — no selecting songs one at a time.

### 🔁 Smart playlists that follow your tags automatically
Tags are usable as smart-playlist (`.nsp`) criteria via the `usertag` field, so a playlist can auto-update as tags
change, instead of needing to be rebuilt by hand every time something does. This criteria field also matches either
source, same as the filter above — if you specifically want playlists built per AI-discovered genre/mood value
with per-artist diversity capping (which a `.nsp` smart playlist criteria field alone can't express), see
[AI Mood Playlists](https://github.com/RFLundgren/AI-Mood-Playlists-Plugin) instead.

### 🔌 A plugin-facing API, with source built in
The tagging system is exposed to plugins through five Subsonic-tier endpoints. `setUserTag.view` (write),
`getUserTags.view` (read one song's tags), `getAllUserTags.view` (discover every tag value in use), and
`getSongsByUserTag.view` (find every song carrying a given value) are **AI-only** — they always write/read
`source=ai`, so a plugin using this API never sees or accidentally interferes with a person's hand-added tags, and
a person's My Tags can never make AI Auto-Tagging's "already classified this track" check wrongly skip it.
`removeUserTag.view` removes by (song, tag name) regardless of source. There's also a native REST API
(`/mediaFileTag`, used by the "Tags" dialog above) for the human-facing side: its `POST`/`DELETE` always
write/remove `source=user`, and its `GET` endpoints accept an optional `?source=ai` or `?source=user` query
parameter to narrow results (omit it to get both, which is what the smart-playlist criteria and list filter do).

A popular tag can match thousands of songs, so `getSongsByUserTag.view` can also return part of them: `count` limits
the number of songs, `offset` skips songs for paging (in a stable order), and `random=true` returns a random sample.
When any of these is given, the response includes `totalCount`, the number of songs with the tag. Without them it
returns every match, as before. A plugin's HTTP response is capped by `Plugins.HTTPMaxResponseSize` (default 32MiB),
and a larger one fails with an error rather than being cut off.

For a Subsonic client (Cirque, for example) that wants to read a person's own My Tags specifically — not the
native REST API, and not mixed in with AI Tags — two read-only endpoints mirror the AI-only family exactly, but
scoped to `source=user`: `getAllMyTags.view` (every My Tag name in use) and `getSongsByMyTag.view` (every song
carrying a given My Tag). These are strictly additive: the `*UserTag` family above is untouched and stays
AI-only, so the AI Auto-Tagging plugin's behavior never changes. There's currently no `setMyTag.view`/
`removeMyTag.view` — writing a My Tag from a client is native-REST-only for now, same as the "Tags" dialog
uses.

`getAllUserTags.view` and `getAllMyTags.view` also accept `withCounts=true`. The response then adds
`userTagCounts` (or `myTagCounts`): one `tag` entry per name, with `name`, `songCount` and `albumCount`. These
are the same numbers the web UI shows (an album counts when at least half its songs carry the tag). Older
servers ignore the parameter, so clients can always send it.

This API is what powers two companion projects, both outside this repo:
[AI Auto-Tagging](https://github.com/RFLundgren/AI-auto-tagging-plugin), which classifies tracks by genre/mood/
language using an AI provider and writes the results as tags, and
[AI Mood Playlists](https://github.com/RFLundgren/AI-Mood-Playlists-Plugin), which builds and maintains a playlist
per discovered AI Tag value from those classifications.

Requested in [navidrome/navidrome discussion #4823](https://github.com/navidrome/navidrome/discussions/4823).

## AI Genre / AI Mood / My Tags Dashboards (Experimental)

Three new sidebar entries — **AI Genres**, **AI Moods**, and **My Tags** — each a chip-grid dashboard in the same
visual style as the existing Genre Exploration page, but built from your tags instead of embedded file metadata.
Click a chip to land on that value's own page, with **Shuffle** and **Create Playlist** actions.

<p align="left">
    <img width="800" src=".github/screenshots/ss-ai-genre-dashboard.png" alt="AI Genre dashboard, showing a grid of chips built from AI Auto-Tagging's genre: tags">
</p>

### 🏷️ Three separate views, split by tag source and category
AI Auto-Tagging's `genre:`/`mood:` tags and a person's own hand-added tags are already kept apart at the storage
level (see **AI Tags vs. My Tags** above) — these dashboards just give each its own browsable page instead of only
being visible as a column in the Songs list. AI Genre and AI Mood split AI Auto-Tagging's combined tag namespace
by its `genre:`/`mood:` prefix into two separate chip grids; My Tags shows whatever personal tags exist, with no
such split since personal tags aren't categorized.

<p align="left">
    <img width="800" src=".github/screenshots/ss-ai-moods-dashboard.png" alt="AI Moods dashboard, a grid of coloured tiles for aggressive, chill, dark, dreamy, energetic and more, each with song and album counts">
</p>

### 🎯 Albums, Top Songs and Recently Added
AI Genre and AI Mood pages are laid out like Genre's own page: albums first, then **Top Songs**, then **Recently
Added**. Tags belong to songs rather than albums, so an album is only listed when **at least half of its songs**
carry the tag. Their chips show both song and album counts. My Tags stays a plain song list, since those tags are
picked song by song. Create Playlist has the
same **exclude skipped**/**exclude duplicates**/**max tracks per artist** options as Genre's own dialog (see
[Genre Exploration](#genre-exploration-experimental) below).

### 📄 Paginated and searchable, same as Genre's song lists
Each song list on a tag's page has real pagination and its own artist/song search box too — the same fix applied to
Genre's Top Songs/Recently Added sections below.

<p align="left">
    <img width="800" src=".github/screenshots/ss-tag-dashboard-songlist.png" alt="A tag's landing page, showing the song list with pagination controls and the search box">
</p>

### 🔘 Each one toggleable independently, including the standard Genre view
All three new dashboards, plus the pre-existing standard Genre view, now have their own show/hide switch under
Settings → Personal. All four default to visible — existing users see no change unless they actively hide one.

<p align="left">
    <img width="800" src=".github/screenshots/ss-personal-view-toggles.png" alt="Personal settings, showing the Show Genre View, Show AI Genre View, Show AI Mood View, and Show My Tags View toggles">
</p>

## Playlist Groups (Experimental)

*Develop only: not in `:stable` yet.*

With a lot of playlists, the list gets hard to navigate. Each playlist can now belong to one **group**, a plain name
you choose, such as `AI Moods`, `Daily Mixes` or `Road trips`.

- **Sidebar:** your playlists show as collapsible group folders, with ungrouped playlists listed below them.
- **Playlists page:** a sortable **Group** column, a group filter, and a **Move to group** bulk action.
- **Creating a playlist:** the Save Queue, Add to Playlist, Genre and Tag dialogs have a group box with your existing
  groups as suggestions. Playlists made from a queue, a genre or a tag start in `Queues`, `Genres` or `Tags`, and you
  can change or clear that before saving.
- **Edit a playlist** to change its group, or clear it.
- Groups belong to the playlist's owner. Other people who can see a shared playlist see it under *Shared with me*, not in
  your group. Names are trimmed, matched ignoring case, can be up to 100 characters, and cannot contain `/` (kept free
  for nested groups later). Moving a playlist to a group does not change its "updated" date.

**Other Subsonic apps.** They see normal, flat playlists and are not affected. Apps that want groups can read an extra
`group` attribute on `getPlaylists` and `getPlaylist`, and send an optional `group` parameter to `createPlaylist` and
`updatePlaylist` (an empty value clears it). The server advertises the `playlistGroups` OpenSubsonic extension. Set
`Subsonic.PlaylistGroups` to `false` (`ND_SUBSONIC_PLAYLISTGROUPS=false`) to hide the attribute and ignore the parameter.

**Plugins.** [AI Mood Playlists](#companion-plugins-and-apps) and [AI Daily Mixes](#companion-plugins-and-apps) (both
v0.4.0 or later) file the playlists they create in a group (`AI Moods`, `AI Genres`, `AI Playlists`, `Daily Mixes`;
each is a setting, and `none` means no group). The group is only applied when a playlist is first created. A
rebuild finds the existing playlist by name wherever you have moved it and replaces its tracks in place without
sending a group, so a playlist you re-filed stays where you put it.

**Cirque.** Cirque for Android and Cirque Desktop read the `group` attribute and show your playlists as groups, with
Move to group and a group box when saving a queue or mix.

## Smart Playlist Editor (Experimental)

*Develop only: not in `:stable` yet.*

Smart playlists fill themselves from rules, such as "rated 4 stars or more, not played in 6 months" or "genre is
Jazz, added this year". Upstream Navidrome can only make them from `.nsp` files placed in the music folder. Here you
can build them in the web UI:

- **Create:** on *Playlists > Create*, turn on **Smart playlist**.
- **Rules:** pick a field (title, artist, album, genre, a My Tag or AI Tag, year, rating, play count, last played,
  date added, loved, another playlist and more), a condition and a value. Match **all** or **any** of the rules, and
  add groups for rules like "Jazz, or anything from the 70s rated 4+".
- **Sort and limit:** for example most played first, 100 songs, or 10% of the matches. Sort by Random for a fresh
  shuffle each time the playlist refreshes.
- **Live preview:** the number of matching songs and the first 50 of them update as you edit.
- **Edit later:** a smart playlist's Edit page shows its rules. Rules the editor has no control for are kept as text
  rows, so nothing is lost. **Edit as text** shows the same rules as an `.nsp` file.

A playlist imported from an `.nsp` file with *Auto-import* on is replaced from the file at the next scan, so the Edit
page warns about that. Turn off Auto-import to keep changes made in the editor.

<p align="left">
    <img width="800" src=".github/screenshots/ss-smart-playlist-editor.png" alt="Editing a smart playlist: a group matching Jazz or the years 1970 to 1979, a sort order, a limit of 50 songs, and a live preview of 15 matching songs. The sidebar shows playlists in groups">
</p>

**API.** `POST /api/playlist/preview` takes a set of rules (the same JSON as a playlist's `rules` field) and returns
`{"count": N, "tracks": [...]}` for the logged-in user without saving anything. Creating or updating a playlist with
a `rules` field through `/api/playlist` already worked.

Subsonic clients use the `smartPlaylists` OpenSubsonic extension instead: `getSmartPlaylist`, `previewSmartPlaylist`
and `saveSmartPlaylist`, described in
[SMART_PLAYLISTS_CLIENT_INTEGRATION.md](SMART_PLAYLISTS_CLIENT_INTEGRATION.md). Cirque for Android and Cirque Desktop
have the same editor, from versions 0.1.220 and 1.0.44.

## Grid and List Views (Experimental)

*Develop only: not in `:stable` yet.*

Artists, Radio and Podcasts get the same grid/list switch Albums already had. Your choice is remembered per page, per
browser.

- **Artists:** a grid of artist images with the name and album count for the selected role, plus love and menu
  buttons and drag and drop. Grid is the default.
- **Radio:** click a station tile to play it. Stations without an uploaded image show the generic icon, or their
  looked-up logo (see [Radio Station Logos](#radio-station-logos-experimental)). Admins get an edit button. List is
  the default.
- **Podcasts:** click a channel to open it. Tiles show the download policy, or "Last refresh failed". List is the
  default.
- A sort menu replaces the column headers in grid view. Bulk delete is only available in list view.

<p align="left">
    <img width="800" src=".github/screenshots/ss-artists-grid.png" alt="Artists in grid view, showing artist photos with album counts">
</p>

<p align="left">
    <img width="800" src=".github/screenshots/ss-podcasts-grid.png" alt="Podcasts in grid view, showing each channel's cover from its feed and its download policy">
</p>

## Radio Station Logos (Experimental)

*Develop only: not in `:stable` yet.*

A radio station with no uploaded image gets its logo looked up in the background: first in the
[Radio Browser](https://www.radio-browser.info) directory (by stream address, then by name), then on the station's
home page. An uploaded image always wins. If a logo is missing or wrong, an admin can press **Refresh image** on the
station's edit page. ICO and SVG icons are skipped.

This sends the station's stream address and name to Radio Browser. Set `EnableExternalServices` to `false`
(`ND_ENABLEEXTERNALSERVICES=false`) to turn off these and all other online lookups. Addresses containing a password
are not sent, and nothing is fetched from private networks.

Podcast channels work the same way: one with no uploaded image gets the cover the feed itself provides. The same
**Refresh image** button is on the radio edit page, and earlier "no image found" results are cleared when you upgrade,
so existing stations and channels are tried again.

<p align="left">
    <img width="540" src=".github/screenshots/ss-radio-grid.png" alt="Radio stations in grid view: 2GB and 2SM with logos found automatically, and Sky News Australia with the generic icon because no logo was found">
</p>

## On-Demand Plugin Actions (Experimental)

Navidrome's plugin config page previously had only one way to interact with a plugin: edit its config fields and
hit Save. There was no way for a plugin to expose a one-off "do something now" action — useful for things you
want to trigger deliberately rather than wait for a schedule, like validating an API key before committing to a
real run.

### 🔘 A button, not just a form
Any plugin can declare one or more named actions in its `manifest.json` (a `name`, a button `label`, and an
optional `description`). Each declared action shows up as its own button in an **Actions** section on that
plugin's config page — no core Navidrome code changes needed per plugin, the button and its label are entirely
driven by what the plugin declares.

### ✅ Immediate result, right there in the UI
Clicking the button calls the plugin synchronously and shows what it returned directly under the button — a
success message, or the plugin's own error text if something went wrong (e.g. an invalid API key). No need to dig
through server logs to find out whether it worked.

### 🤖 First real use: AI Auto-Tagging's "Test Model" button
[AI Auto-Tagging](https://github.com/RFLundgren/AI-auto-tagging-plugin) uses this to add a **Test Model** button
to its own config page — it sends one small request to your configured AI provider/model/API key, without
touching your library or writing any tags, so you can confirm your settings actually work before kicking off a
real scan across potentially thousands of tracks (and real provider cost). See that plugin's README for what the
button does and what the result messages mean.

<p align="left">
    <img width="700" src=".github/screenshots/ss-ai-autotag-actions.png" alt="The AI Auto-Tagging config page Actions section: a Test Model button with a green OK result, plus Classify Now and Remove All AI Tags">
</p>

### ⏱️ Pauses, time limits and large responses
A plugin that pauses, for example to respect a service's rate limit or before a retry, really waits. The wait counts
towards the call's time limit and ends early when the plugin is unloaded. A plugin's HTTP response can be up to
`Plugins.HTTPMaxResponseSize` (32 MiB by default); a larger one is an error instead of being cut short.

### 🔌 For plugin developers
Implementing an action requires the plugin to export the new action capability's `nd_on_action` function
(`github.com/navidrome/navidrome/plugins/pdk/go/action` for Go plugins - register it alongside your other
capabilities, then dispatch on `ActionRequest.Name` in your handler) and declare the same action name(s) in
`manifest.json`'s `actions` array. The plugin must also be enabled/loaded for its actions to run - like config
changes, an action call goes to the currently loaded instance.

## Skip / Auto-Pass Disliked Songs (Experimental)

Some songs in your library you never want to hear again, but don't want to delete or maintain a separate exclusion
playlist for. This fork lets you flag a song as skipped, and the player automatically passes over it whenever it
comes up next — during shuffle, a playlist, an album, anywhere.

### ⏭️ Flag it once, skip it everywhere
Mark a song as skipped with the ⊘ button on its row. Nothing is deleted or hidden — the song stays exactly where it is in
your library, the player just automatically advances past it during playback.

### 🔁 Takes effect immediately, even mid-session
Flagging a song already sitting in your current queue skips it right away, not just for songs added afterward.

### 👀 Still visible, just dimmed
Skipped songs stay in the song list (dimmed, not hidden) and remain fully playable with an explicit click — the
auto-skip only kicks in during normal advance/auto-play.

### 📱 In other apps
Apps can flag songs with `skip.view` and `unskip.view`, and read `skipped` on each song. Cirque uses both.

Requested in [navidrome/navidrome discussion #3899](https://github.com/navidrome/navidrome/discussions/3899).

## Enhanced Scrobble Attribution (Pulse Integration)

Beyond just recording that a song was played, this fork adds richer context about *how* and *where* it was played
to the scrobbling pipeline.

### 📡 Client, source, and playback-mode context
Every play is stored with its `client`, `source`, `origin` and `playback_mode`. Apps send the last three as `source`,
`origin` and `playbackMode` on `scrobble.view` and `reportPlayback.view` (e.g. distinguishing "Android Auto" from "Web" from "Windows Desktop").

### 🔌 Available to plugins too
The Plugin API's `ScrobbleRequest`/`NowPlayingRequest` types carry the same attribution fields, so a companion
plugin (built for this fork's own Pulse project) can build listening stats like "you mostly listen via your
Favorites mix" without needing a separate external bridge process.

### 📱 `nd_source`: precise Cirque client identification
`nd_source` identifies which Cirque client variant sent the request. On `scrobble.view` it takes the place of `source`,
and either one is validated against a fixed allowlist (`android_phone`, `android_tablet`,
`android_tv`, `android_auto`, `windows_desktop`); anything else is silently ignored rather than rejecting the
request, so standard Subsonic clients that never send it are completely unaffected. It's read on `scrobble.view`,
and on `createBookmark.view` for podcast episodes.

### 🎙️ Podcast plays get the same treatment
Podcast episode plays now dispatch to plugins too, through a new `PodcastScrobbler` capability
(`OnPodcastPlayed`/`PodcastPlayedRequest`, mirroring the song-scrobble `Scrobbler` capability) — carrying username,
player name, `nd_source`, and episode metadata. A plugin like Pulse can now build unified listening stats across
songs *and* podcasts instead of only seeing half the picture. See
[plugins/capabilities/README.md](plugins/capabilities/README.md#available-capabilities) for the full capability
reference if you're writing a plugin against this.

## Genre Exploration (Experimental)

Genre browsing in upstream Navidrome means filtering the Albums view by genre by hand. This fork adds a real
sidebar entry: a colored dashboard of every genre, and a dedicated page per genre.

<p align="left">
    <img width="800" src=".github/screenshots/ss-genre-dashboard.png" alt="Genre dashboard, showing a grid of colored gradient chips with song and album counts">
</p>

### 🎨 A dashboard, not just a list
Every genre gets its own colored gradient chip (the same genre always renders the same color) showing its song and
album counts at a glance, instead of a plain text list you have to scan line by line.

### 🎼 A genre is a real page, not a filter you have to remember
Click a genre and land on its own page — the albums in that genre, its top songs by play count, recently added
tracks, and a shuffle action, all scoped to that genre automatically.

### 🔀 Shuffle or create a playlist, right from the genre page
Shuffle queues a large randomized set of the genre's songs. "Create Playlist" goes further — pick how many tracks
you want, with three more knobs to shape the result:

- **Exclude skipped songs** — leaves out anything you've flagged as skipped (see
  [Skip / Auto-Pass Disliked Songs](#skip--auto-pass-disliked-songs-experimental) below).
- **Exclude duplicate versions of the same song** (on by default) — collapses a song that appears on both the
  studio album and a "Best Of" compilation down to one copy, matching by MusicBrainz Recording ID, then ISRC, then
  title/artist/duration similarity for files with neither. Turn it off if you'd rather let a live version and a
  studio version of the same song both appear.
- **Max tracks per artist** (optional, blank = unlimited) — caps how many songs from any one artist can land in the
  generated playlist, so a prolific artist doesn't dominate a random selection.

<p align="left">
    <img width="500" src=".github/screenshots/ss-create-playlist-dialog.png" alt="Create Playlist dialog, showing track count, exclude skipped, exclude duplicates, and max tracks per artist">
</p>

### 📄 Paginated and searchable, not capped at one page
Both Top Songs and Recently Added show real pagination controls instead of silently cutting off after the first
page, and each has its own search box scoped to that section — type an artist or song title to narrow it down
without leaving the genre page.

Requested across [navidrome/navidrome discussion #2631](https://github.com/navidrome/navidrome/discussions/2631),
[#4249](https://github.com/navidrome/navidrome/discussions/4249), and
[#4656](https://github.com/navidrome/navidrome/discussions/4656).

## Genre Merging (Experimental)

Inconsistently-tagged files often produce near-duplicate genres — "Hip-Hop", "Hip Hop", and "HipHop" all showing up
as separate entries. This fork lets an admin define a merge, and applies it where genre data is actually cleaned
during scanning, so the fix isn't limited to this web UI.

<p align="left">
    <img width="800" src=".github/screenshots/ss-genre-merge.png" alt="Merge Genres admin page, showing multi-select source genres and a target genre field">
</p>

### 🎯 One merge, every surface in sync
Because canonicalization happens at scan time (not as a read-time filter), the merge is visible everywhere genre
data is read from: the genre index and per-genre pages in this UI, every Subsonic-compatible client (including
Cirque), and smart-playlist criteria matching on genre.

### ⚙️ Admin-only, under Settings
Go to Settings > Genre Merges. Pick one or more genres and the genre they should count as in a single action — type
a name that doesn't exist yet to merge into a brand new genre. Existing merges are editable (click one to change
what it points to) and deletable (select rows and delete to unmerge), so fixing a mistake or re-pointing a merge
never means deleting and recreating it from scratch. Merges take effect the next time each affected file's tags are
actually re-read — a normal quick Scan Now skips files whose mtime on disk hasn't changed, which includes every file
already in your library, so **a Full Scan is required** to apply a new merge to existing data (new/changed files
pick it up on their next normal scan either way). Chained merges flatten automatically (merging B into C after A was
already merged into B repoints A straight at C), and merges that would create a cycle are rejected.

## Admin-Controlled Feature Access (Experimental)

This fork adds several opt-in features beyond stock Navidrome. Not every admin wants every user to see all of
them — an admin can now revoke any individual user's access to **Folders**, **AI Tags**, **My Tags**, or
**Podcasts**, one feature at a time, per user, without affecting anyone else on the server.

### 🔓 Opt-out, not opt-in
Every feature is enabled by default for every user — existing users see no change at all unless an admin actively
revokes something. There's nothing to configure just to keep current behavior.

### 🚫 Revoked means gone, not just hidden
Turning a feature off for a user removes it completely for them: the sidebar entry disappears, their own
Settings → Personal show/hide toggle for it disappears too (there'd be nothing left for it to control), and the
underlying API/Subsonic endpoints stop returning that user's data for it — this isn't just a UI hint, the
server-side query layer enforces it too, so a revoked user can't see it by calling the API directly either.

### ⚙️ Managed from each user's edit page
Go to Settings → Users, open a user, and use the new **Fork Feature Access** checkboxes to grant or revoke Folders,
AI Tags, My Tags, and Podcasts individually for that user. Admin accounts always have full access to everything
and aren't affected by these checkboxes — the gate only applies to non-admin users.

## Audio Quality Badges (Experimental)

Upstream shows `FLAC` for a CD rip and a 24/192 master alike. This fork shows the resolution and colours it:

| Colour | Meaning | Example |
|---|---|---|
| Purple | DSD | `DSD64` |
| Gold | Lossless above 48 kHz | `FLAC 24/96` |
| Blue | 24-bit lossless at 48 kHz or below | `FLAC 24/48` |
| Green | CD quality lossless | `FLAC 16/44.1` |
| None | Lossy | `MP3 320` |

Track badges appear in the song, album and playlist lists and in the player (hover over the song title). Albums get
a badge on their cover, page and table row. An album takes its **lowest** track's tier, so one MP3 means no badge,
and it shows the resolution only when every track matches. The colour is dropped while the server is transcoding.
Existing libraries are filled in during the upgrade, without a rescan.

The badge describes the file, not what reaches your speakers, and can't detect an upsampled rip. Subsonic clients
get the same classification as a `qualityTier` field (`dsd`, `hires`, `24bit`, `cd`) on songs and albums.

<p align="left">
    <img width="800" src=".github/screenshots/ss-quality-badges.png" alt="An artist page where every album cover carries a colour-coded quality badge, green for 16/44.1 and blue for 24/44.1">
</p>

## Lyrics Panel (Experimental)

The microphone button in the web player opens a panel with the current song's lyrics. Timed lyrics scroll along
with the current line highlighted, and clicking a line jumps there. Lyrics without timestamps show as plain text.

The panel shows the same lyrics other Subsonic clients get: embedded in the file, in a sidecar file such as
`song.lrc` or `song.txt`, or from a lyrics plugin, in the order set by `ND_LYRICSPRIORITY`. It replaces the
player's previous one-line display, which only showed timed lyrics embedded in the file.

Lyrics with a time for every word (TTML, Lyricsfile or Enhanced LRC) light up word by word *(develop only)*.

### Find a song by its words

*Develop only: not in `:stable` yet.*

**Find by Lyrics** in the sidebar searches the words of every song that has lyrics in the file or in a sidecar file.
Type a line you remember; a few wrong words are fine. The best matches come first, each with the line that matched.

<p align="left">
    <img width="800" src=".github/screenshots/ss-find-by-lyrics.png" alt="The Find by Lyrics page: a remembered line typed into the box, and the matching songs with the line that matched">
</p>

The search index is built in the background after the server starts and updated after each scan. Lyrics from plugins
are not indexed. Set `ND_SUBSONIC_LYRICSSEARCH=false` to turn the search and its index off. Clients can use the same
search through the `lyricsSearch` OpenSubsonic extension, described in
[LYRICS_CLIENT_INTEGRATION.md](LYRICS_CLIENT_INTEGRATION.md).

<p align="left">
    <img width="800" src=".github/screenshots/ss-lyrics-panel.png" alt="An album page with the lyrics panel open on the right, the current line in bold, and a Quality column showing FLAC 16/44.1 on every track">
</p>

## Cirque Connect (Experimental)

*Develop only: not in `:stable` yet.*

Move your music between your own devices, or use one as the remote for another.

- **Resume:** open the app on another device and carry on from the same song and second.
- **Continue on another device:** send what's playing to a device that has the app open. It starts there and pauses
  here.
- **Remote control:** see what your other devices are playing, and use play, pause, next, previous, seek and volume.

The server passes messages between devices signed in to the same account. What each device is playing is kept in memory
only, and nobody else sees it. Podcast episodes and internet radio aren't handed over.

[Cirque and Cirque Desktop](#companion-plugins-and-apps) use it; remote control needs version 0.1.220 or 1.0.44. Any Subsonic app can add it through the
`cirqueConnect` OpenSubsonic extension, described in
[CONNECT_CLIENT_INTEGRATION.md](CONNECT_CLIENT_INTEGRATION.md). Resuming uses the standard Subsonic play queue. Set
`ND_SUBSONIC_CIRQUECONNECT=false` to turn the other two off.

## Live Gigs (Experimental)

*Develop only: not in `:stable` yet.*

With the [Live Gigs](#companion-plugins-and-apps) plugin set up, a **Live Gigs** page appears in the sidebar with
upcoming gigs by the artists in your library, month by month.

- **Where:** near home (within 50, 100, 250 or 500 km), a country, Europe, or everywhere.
- **Search** by artist, venue or city. Festivals are found by name too.
- **Tickets** opens the ticket page. Postponed and rescheduled gigs are marked.
- **Artist pages** list the artist's next three gigs, with a link to the rest.

Without the plugin, none of this appears. Each person can hide it with **Show Live Gigs** in their Personal settings.
Concert data by [JamBase](https://www.jambase.com).

## Latest Releases and Lineup Changes (Experimental)

*Develop only: not in `:stable` yet.*

With the [New Releases](#companion-plugins-and-apps) plugin set up, an artist's page gets a **Latest** section:

- **Releases:** recent and announced albums and EPs with their covers. Each is marked *Upcoming* or *In library* where
  that applies, and links to MusicBrainz.
- **Lineup changes:** who joined or left the band, and when, with their instruments and the members MusicBrainz lists
  now.

It only appears when there is something to show, and never without the plugin. Hide it with **Show Latest on Artist
Pages** in your Personal settings. Covers are loaded from the Cover Art Archive.

## Show or Hide Each Page

Click the person icon, then **Personal**. Each extra page has its own switch: Folder View, Podcasts, Genre View, AI
Genre, AI Mood and My Tags. `:develop` adds Find by Lyrics, Live Gigs and Latest on Artist Pages. They are all on to
begin with, and the choice is saved in your browser.

## Built-in Help

Click the person icon, then **Fork Features**, for step-by-step instructions covering every feature on this page and
every companion plugin, including how to set each plugin up. Type in the search box to find a topic. The step-by-step
articles are in `:develop`; `:stable` has a shorter overview.

<p align="left">
    <img width="800" src=".github/screenshots/ss-fork-help.png" alt="The Fork Features help window with its search box and a list of topics">
</p>

## Settings This Fork Adds

Set these like any other Navidrome option: as environment variables, or in the config file under the name in the second
column. Restart the server afterwards.

| Environment variable | Config file | Default | What it does |
|---|---|---|---|
| `ND_PODCASTS_ENABLED` | `Podcasts.Enabled` | `true` | Podcasts for the whole server. |
| `ND_PODCASTS_SCHEDULE` | `Podcasts.Schedule` | off | How often to check feeds and clean up old downloads, for example `@every 1h`. |
| `ND_PODCASTS_STORAGEFOLDER` | `Podcasts.StorageFolder` | `podcasts` in the data folder | Where downloaded episodes are kept. |
| `ND_PODCASTS_DOWNLOADCONCURRENCY` | `Podcasts.DownloadConcurrency` | `3` | How many episodes download at once. |
| `ND_PODCASTS_DEFAULTDOWNLOADPOLICY` | `Podcasts.DefaultDownloadPolicy` | `none` | Policy for new subscriptions: `none` (stream only), `new` or `all`. |
| `ND_PODCASTS_MAXDOWNLOADSIZEMB` | `Podcasts.MaxDownloadSizeMB` | `0` (no limit) | Largest episode to download, in MB. |
| `ND_PODCASTS_ALLOWPRIVATENETWORKS` | `Podcasts.AllowPrivateNetworks` | `false` | Allow feeds on your own network. |
| `ND_SUBSONIC_FOLDERBROWSING` | `Subsonic.FolderBrowsing` | `false` | Let Subsonic apps browse folders on disk instead of the artist list. |
| `ND_SUBSONIC_PLAYLISTGROUPS` *(develop)* | `Subsonic.PlaylistGroups` | `true` | Share playlist groups with apps. |
| `ND_SUBSONIC_CIRQUECONNECT` *(develop)* | `Subsonic.CirqueConnect` | `true` | Continue on another device, and remote control. |
| `ND_SUBSONIC_LYRICSSEARCH` *(develop)* | `Subsonic.LyricsSearch` | `true` | Find by Lyrics and its index. |
| `ND_PLUGINS_HTTPMAXRESPONSESIZE` *(develop)* | `Plugins.HTTPMaxResponseSize` | `32MiB` | Largest HTTP response a plugin can receive. |

Navidrome's own `ND_ENABLEEXTERNALSERVICES=false` also turns off [radio logo](#radio-station-logos-experimental) lookups.

## API Additions for App Developers

Standard Subsonic apps keep working without changes. An app that wants more can check `getOpenSubsonicExtensions` for
the extensions below, and must hide the feature when its extension is missing.

| Extension | Endpoints and fields | Guide |
|---|---|---|
| `smartPlaylists` *(develop)* | `getSmartPlaylist`, `previewSmartPlaylist`, `saveSmartPlaylist`; `smartEditable` on playlists | [Smart playlists](SMART_PLAYLISTS_CLIENT_INTEGRATION.md) |
| `cirqueConnect` *(develop)* | `connectEvents`, `getConnectDevices`, `connectCommand`, `connectState` | [Cirque Connect](CONNECT_CLIENT_INTEGRATION.md) |
| `lyricsSearch` *(develop)* | `searchLyrics` | [Lyrics](LYRICS_CLIENT_INTEGRATION.md) |
| `playlistGroups` *(develop)* | `group` on `getPlaylists`, `getPlaylist`, `createPlaylist` and `updatePlaylist` | [Playlist groups](#playlist-groups-experimental) |

Other additions to the Subsonic API have no extension name:

| Area | Endpoints and fields |
|---|---|
| Podcasts | The standard podcast endpoints, plus `markPodcastEpisodeListened` and `markPodcastEpisodeUnlistened`; bookmarks and `scrobble` accept episode IDs |
| Skipped songs | `skip`, `unskip`; `skipped` on songs |
| AI Tags | `setUserTag`, `removeUserTag`, `getUserTags`, `getAllUserTags`, `getSongsByUserTag` |
| My Tags (read only) | `getAllMyTags`, `getSongsByMyTag` |
| Audio quality | `qualityTier` on songs and albums |
| Play attribution | `source`, `origin`, `playbackMode` and `nd_source` when reporting a play |

For plugin developers, the fork adds the [on-demand action](#on-demand-plugin-actions-experimental) and
[podcast scrobbler](#enhanced-scrobble-attribution-pulse-integration) capabilities. See
[plugins/README.md](plugins/README.md).

## Translations

Navidrome uses [POEditor](https://poeditor.com/) for translations, and we are always looking 
for [more contributors](https://www.navidrome.org/docs/developers/translations/)

<a href="https://poeditor.com/"> 
<img height="32" src="https://github.com/user-attachments/assets/c19b1d2b-01e1-4682-a007-12356c42147c">
</a>

## Documentation
All documentation can be found in the project's website: https://www.navidrome.org/docs. 
Here are some useful direct links:

- [Overview](https://www.navidrome.org/docs/overview/)
- [Installation](https://www.navidrome.org/docs/installation/)
  - [Docker](https://www.navidrome.org/docs/installation/docker/)
  - [Binaries](https://www.navidrome.org/docs/installation/pre-built-binaries/)
  - [Build from source](https://www.navidrome.org/docs/installation/build-from-source/)
- [Development](https://www.navidrome.org/docs/developers/)
- [Subsonic API Compatibility](https://www.navidrome.org/docs/developers/subsonic-api/)

## Screenshots

A few more views of this fork. For the standard Navidrome screens, see the
[upstream screenshots](https://github.com/navidrome/navidrome#screenshots).

<p align="left">
    <img width="49%" src=".github/screenshots/ss-quality-badges.png" alt="Quality badges on an artist page">
    <img width="49%" src=".github/screenshots/ss-lyrics-panel.png" alt="Lyrics panel beside an album">
</p>
<p align="left">
    <img width="49%" src=".github/screenshots/ss-podcasts-grid.png" alt="Podcasts grid view">
    <img width="49%" src=".github/screenshots/ss-ai-moods-dashboard.png" alt="AI Moods dashboard">
</p>
<p align="left">
    <img width="49%" src=".github/screenshots/ss-mood-playlists.png" alt="Generated mood and genre playlists">
    <img width="49%" src=".github/screenshots/ss-pulse-recap.png" alt="Pulse weekly recap">
</p>
