# Smart playlists: client integration

A smart playlist fills itself from rules, such as "genre is Jazz, rated 4 or more". This document is the wire
contract for the `smartPlaylists` OpenSubsonic extension of navidrome_experimental, which lets a Subsonic client
read, preview and save those rules. Any Subsonic client may implement it.

## Detecting support

`getOpenSubsonicExtensions` lists `{ "name": "smartPlaylists", "versions": [1] }`. Clients must hide every control
for making or editing smart playlists when it is missing.

A playlist in `getPlaylists` and `getPlaylist` has `smartEditable: true` when it is a smart playlist and the user may
change its rules: they own it, or they are an admin. It is left out otherwise.

## Endpoints

All endpoints are under `/rest`, use normal Subsonic authentication, and accept GET or form POST. Use POST when sending
`rules`, because they can be longer than a URL allows.

### getSmartPlaylist

| Parameter | Required | Notes |
| --- | --- | --- |
| `id` | yes | The playlist's id. |

```json
{ "subsonic-response": { "status": "ok", "smartPlaylist": {
  "id": "3Fk...", "name": "Top jazz", "comment": "", "public": false, "group": "Jazz", "songCount": 84,
  "synced": false,
  "rules": "{\"all\":[{\"is\":{\"genre\":\"Jazz\"}},{\"gt\":{\"rating\":3}}],\"sort\":\"rating\",\"order\":\"desc\",\"limit\":100}"
} } }
```

- `rules` is JSON **text**, in the same format as an `.nsp` file. Parse it a second time.
- `synced: true` means the playlist was imported from an `.nsp` file with Auto-import on. The next scan puts the
  file's rules back, so warn the user before they edit it.
- Error 50 when the user may not edit it, 70 when it doesn't exist, 0 when it isn't a smart playlist.

### previewSmartPlaylist

Lists the songs that match a set of rules. Nothing is saved.

| Parameter | Required | Notes |
| --- | --- | --- |
| `rules` | yes | JSON text. |
| `count` | no | The most songs to list: 0 to 500, 50 by default. |

Returns `smartPlaylistPreview` with `songCount`, which is how many songs a playlist with these rules would hold, and
`song`, the first of them in the rules' order. Bad rules return error 0 with a message that says what is wrong.

### saveSmartPlaylist

Creates a smart playlist, or changes one when `playlistId` is sent.

| Parameter | Required | Notes |
| --- | --- | --- |
| `playlistId` | to change one | Must already be a smart playlist. A normal playlist is never converted. |
| `name` | for a new one | |
| `rules` | for a new one | JSON text. |
| `comment`, `public` | no | |
| `group` | no | As in `playlistGroups`: an empty value clears the group. |

When changing a playlist, anything not sent stays as it is. Returns the saved `smartPlaylist`, already filled from its
new rules, so `songCount` is right.

## Rules

`{"all": [...]}` or `{"any": [...]}`, plus optional `sort`, `order` (`asc` or `desc`), and `limit` (songs) or
`limitPercent` (1 to 100). Each entry is one rule, `{"<operator>": {"<field>": <value>}}`, or a nested `all` or `any`.

| Field type | Operators |
| --- | --- |
| Text | `is`, `isNot`, `contains`, `notContains`, `startsWith`, `endsWith` |
| Number | `is`, `isNot`, `gt`, `lt`, `inTheRange` (`[from, to]`) |
| Date | `inTheLast`, `notInTheLast` (days), `before`, `after`, `inTheRange` (`YYYY-MM-DD`) |
| Yes/no | `is` |
| Another playlist | `inPlaylist`, `notInPlaylist` with `{"id": "<playlist id>"}` |

The field `usertag` matches My Tags and AI Tags.

A client must keep what it doesn't understand. Rules can hold operators, fields and top-level keys (`offset`,
`refreshDelay` and later ones) that a client has no control for. Write those back unchanged when saving.
