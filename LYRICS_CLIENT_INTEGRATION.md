# Lyrics: client integration

How Subsonic clients get word-timed lyrics from navidrome_experimental, and search the library by a
remembered line. Word timing is standard OpenSubsonic. The search is an extension of this server.

## Word-timed lyrics

Ask for them with `getLyricsBySongId?id=...&enhanced=true` when `getOpenSubsonicExtensions` lists
`songLyrics` version 2. The server reads word timing from TTML, Lyricsfile and Enhanced LRC, embedded or in
a sidecar file.

Each entry of `structuredLyrics` still has its `line` list. An entry with word timing also has `cueLine`:

| Field | Notes |
| --- | --- |
| `index` | Position in `line` this belongs to. Several cue lines can share one index, for example a duet. |
| `value` | The text the cues point into. |
| `cue[].start`, `cue[].end` | Milliseconds. `end` can be missing. |
| `cue[].byteStart`, `cue[].byteEnd` | UTF-8 byte offsets into `value`, both inclusive. |

- Offsets count bytes, not characters. Decode `value` as UTF-8 before slicing.
- Give the text between two cues to the first one, so spaces and punctuation are not lost.
- Apply the entry's `offset` to cues as well as lines.
- `enhanced=true` can also return entries of `kind` `translation` or `pronunciation`. Show `main` ones.

## Searching by a line: `lyricsSearch`

`getOpenSubsonicExtensions` lists `{ "name": "lyricsSearch", "versions": [1] }` when the server has it
turned on (`ND_SUBSONIC_LYRICSSEARCH`, default `true`). Clients must hide the search when it is missing.

### searchLyrics

Under `/rest`, with normal Subsonic authentication.

| Parameter | Required | Notes |
| --- | --- | --- |
| `query` | yes | The words the listener remembers. Fewer than 2 characters finds nothing. |
| `count` | no | Default 20, at most 200. |
| `offset` | no | Default 0, for paging. |
| `musicFolderId` | no | Limits the search to one or more libraries. |

```json
"lyricsSearchResult": {
  "match": [
    { "line": "We're no strangers to love", "start": 18800, "song": { "id": "...", "title": "..." } }
  ]
}
```

- `song` is a normal `Child`. A song appears once, with the line that fits best.
- `start` is the line's time in milliseconds, missing when the lyrics have no timing. A client can use it to
  start the song at that line.
- `match` is missing or empty when nothing fits.
- Best matches come first. Case, accents and punctuation don't matter. A line that has the exact phrase
  ranks above one that has only the words. With three words or more, some may be wrong.
- Only songs in libraries the user can open are found.

### What is indexed

Lyrics embedded in the file and in sidecar files, following `ND_LYRICSPRIORITY`. Lyrics from plugins are not
indexed. The index is built in the background after the server starts and updated after each scan, so right
after an upgrade a search can miss songs for a few minutes.
