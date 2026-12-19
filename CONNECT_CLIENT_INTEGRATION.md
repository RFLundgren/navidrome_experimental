# Cirque Connect: client integration

Cirque Connect lets a listener move playback between their own devices. This document is the wire
contract for the `cirqueConnect` OpenSubsonic extension of navidrome_experimental. Any Subsonic
client may implement it.

## Phases

| Phase | What | Server support |
| --- | --- | --- |
| 1. Resume from another device | Clients save the queue with `savePlayQueue` under a per-device client name, and offer "Resume from <device>" when `getPlayQueue` shows another device saved it. | Standard Subsonic. No extension needed. |
| 2. Continue on… | A device lists the user's other online devices and sends one of them a `transfer` command. The target loads the saved queue and plays it. | `cirqueConnect` version 1 (this document). |
| 3. Remote control | Each device reports what it is playing. Another device shows it and sends play, pause, next, previous, seek and volume. | `cirqueConnect` version 2. |

## Detecting support

`getOpenSubsonicExtensions` lists `{ "name": "cirqueConnect", "versions": [1, 2] }` when the server
has it turned on (`ND_SUBSONIC_CIRQUECONNECT`, default `true`). Clients must hide every Phase 2 control
when the extension is missing, and every Phase 3 (remote control) control when version 2 is missing.
A version 1 server ignores `connectState` calls (unknown endpoint) and rejects the new commands.

## Phase 1 conventions (any server)

- Send the per-device client name only with `savePlayQueue`, for example `c=Cirque Android (Pixel 8)`,
  `c=Cirque TV (Shield)` or `c=Cirque Desktop (OFFICE-PC)`. Keep the usual client name on every other
  call so scrobbles and player settings are unchanged.
- The server stores that name as `changedBy` on the queue. A client shows the name in brackets as the
  device label.
- Save only after playback has started on this device, so opening a client never overwrites the queue
  another device left.
- Navidrome writes `changed` with a local offset and 7 decimals, for example
  `2026-12-18T11:54:12.3749457+11:00`. Parse it as an offset date-time.

## Devices

A device is one running client with Cirque Connect on. It has:

| Field | Type | Notes |
| --- | --- | --- |
| `id` | string | Chosen by the client, stable across restarts (a random UUID saved on first run). At most 64 characters. |
| `name` | string | Shown to the user, for example `Pixel 8` or `OFFICE-PC`. At most 60 characters. |
| `type` | string | `phone`, `tv`, `desktop` or `other`. Picks the icon. |
| `client` | string | The `c` parameter of the event stream request. Informational. |
| `connectedAt` | string | ISO 8601 time the device's event stream opened. |
| `state` | object | Version 2: what the device last reported with `connectState` (see below). Absent until it reports. |

A device is online while its event stream is open. Devices are kept in memory, per user, so a server
restart empties the list until devices reconnect. A user only ever sees and commands their own devices.

## Endpoints

All endpoints are under `/rest`, use normal Subsonic authentication, and accept GET or form POST.

### connectEvents

Opens the device's event stream (server-sent events) and registers the device as online.

| Parameter | Required | Notes |
| --- | --- | --- |
| `id` | yes | Device id. |
| `name` | yes | Device name. |
| `type` | no | `phone`, `tv`, `desktop` or `other` (default). |

The response is `text/event-stream`, not a Subsonic envelope. Errors before the stream opens (missing
parameter, extension turned off) come back as a normal Subsonic error.

Opening a second stream with the same `id` closes the first one. The server sends a comment line
(`: keepalive`) every 15 seconds. Clients should reconnect with a back-off (for example 2, 5, 15, then 30
seconds) when the stream ends.

Events, each with a JSON `data` line:

| Event | Data | When |
| --- | --- | --- |
| `hello` | `{"id":"<this device id>"}` | Right after the stream opens. |
| `devices` | `{"devices":[<device>, ...]}`, every online device of the user, this one included, sorted by name | After `hello`, and whenever a device joins or leaves. |
| `command` | `{"command":"transfer","from":{"id":"...","name":"..."}}` | Another device sent this one a command. Version 2 adds the commands below; seek carries `"position"` (ms) and volume carries `"volume"` (0 to 100). |
| `state` | `{"id":"<device id>","state":<state>}` | Version 2: another of the user's devices reported its playback. Not sent to the device that reported it. |

### getConnectDevices

Lists the user's online devices, sorted by name.

```json
{ "subsonic-response": { "status": "ok", "connectDevices": { "device": [
  { "id": "6f1c...", "name": "Pixel 8", "type": "phone", "client": "Cirque", "connectedAt": "2026-12-18T12:00:00Z" }
] } } }
```

### connectCommand

Sends a command to one of the user's online devices.

| Parameter | Required | Notes |
| --- | --- | --- |
| `target` | yes | The target device id. |
| `command` | yes | `transfer`; version 2 adds `play`, `pause`, `next`, `previous`, `seek` and `volume`. |
| `from` | no | The sending device id, so the target can say who sent it. |
| `position` | for `seek` | Milliseconds into the current song. Negative values become 0. |
| `volume` | for `volume` | 0 to 100. Values outside are clamped. |

Returns an empty `ok` response once the command is queued for the target. Returns error 70 when the
target is not online, and error 10 or 0 for a missing or unknown command.

## Continue on… (transfer)

1. The sender saves its queue with `savePlayQueue` (Phase 1 conventions) and waits for `ok`.
2. The sender calls `connectCommand?target=<id>&command=transfer&from=<own id>`.
3. On `ok`, the sender pauses its own playback.
4. The target receives the `command` event, calls `getPlayQueue`, and starts that queue at the saved
   song and position. It should not show a "Resume from" offer for that queue afterwards.
5. If the target cannot play it (for example the queue is empty), it does nothing; the sender's
   playback is paused, and the user can press Play there again.

## Remote control (version 2)

### State

A device's playback state:

| Field | Type | Notes |
| --- | --- | --- |
| `state` | string | `playing`, `paused` or `stopped`. |
| `songId` | string | The song's id, when it is a library song. |
| `title`, `artist`, `album` | string | What to show. At most 200 characters each. Radio and podcasts may fill only `title`. |
| `coverArt` | string | A `getCoverArt` id. |
| `position` | number | Milliseconds into the song, as of `updatedAt`. |
| `duration` | number | Milliseconds. Absent or 0 when unknown (for example radio). |
| `volume` | number | 0 to 100. Absent when the device's volume can't be set this way. |
| `updatedAt` | string | Server time the state arrived. |

A controller shows the position moving on its own while `state` is `playing`: position plus the time since
the event arrived. It does not need a report every second.

### connectState

A device reports its own playback state.

| Parameter | Required | Notes |
| --- | --- | --- |
| `id` | yes | This device's id. Its event stream must be open. |
| `state` | yes | `playing`, `paused` or `stopped`. |
| `songId`, `title`, `artist`, `album`, `coverArt` | no | As in the table above. |
| `position`, `duration` | no | Milliseconds. |
| `volume` | no | 0 to 100. Leave it out (or send -1) when the volume can't be set remotely. |

Returns an empty `ok`, or error 70 when this device's stream is not open (reconnect first). The server keeps
the last state with the device, lists it in `devices` events and `getConnectDevices`, and sends a `state`
event to the user's other devices. The state goes when the device goes offline.

When to report: right after `hello`, and whenever the song, play or pause, a seek or the volume changes.
Clients should wait about half a second and send only the newest state when changes come quickly (for
example while dragging a volume slider). No report is needed while a song simply plays on.

### Commands

| Command | What the target does |
| --- | --- |
| `play` | Resumes playback. Does nothing when there is no queue. |
| `pause` | Pauses. |
| `next` / `previous` | Skips, as its own next and previous buttons would. |
| `seek` | Moves to `position` ms in the current song. |
| `volume` | Sets its player volume to `volume` (0 to 100). A device that reports no volume ignores it. |

After acting on a command, the target reports its new state with `connectState`, so every controller
updates. A controller may update its own view straight away, then correct it when the state arrives.

### Privacy

Only the user's own devices see the state. Nothing is stored on disk.
