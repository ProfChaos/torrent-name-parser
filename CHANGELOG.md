# Changelog

## v0.6.1 (2027-01-01)

### Fixed

- A season range at the end of a name, as in `Show.S01-S03.mkv`, is no longer
  read as a group.

## v0.6.0 (2026-12-20)

This release changes the API and the JSON output. There is no compatibility
layer for v0.5.

### Breaking: Go API

| v0.5 | v0.6 |
| --- | --- |
| `ParseName(name)` | `Parse(name)`; `ParseName` still works but is deprecated |
| `Torrent.Season`, `-1` for none or several | `Torrent.Seasons`, empty for none |
| `Torrent.Episode` | `Torrent.Episodes`, which lists every episode |
| `Torrent.Hdr`, `Torrent.HdrTypes` | `Torrent.HDR`, `Torrent.HDRTypes` |
| `Source`, `Codec` and `Audio` fields of type `string` | Types `Source`, `Codec` and `Audio`, with constants |
| `Resolution.Verify()` | `Resolution.Valid()` |
| `DebugParser(name)` | `DebugParser(w, name)`, which returns an error |

- `Unknown` is now the zero value of `ContentType`, so the numeric values of
  `TV` and `Movie` changed.
- The unused `FindNumberOptions`, `FindNumbersOptions`, `FindStringOptions` and
  `FindStringsOptions` types are gone.
- `Scan` replaces the whole `Torrent` instead of keeping fields that are missing
  from the JSON, and leaves it unchanged on an error.

### Breaking: values and JSON

- `contentType` is `"tv"`, `"movie"` or `"unknown"` instead of a number.
- `season` and `episode` are gone. Use `seasons` and `episodes`.
- `audio` holds only the codec, in lower case. The channel layout and Atmos moved
  to `channels` and `atmos`, so `DDP5.1 Atmos` is now `dd+`, `5.1` and `true`.
- `source` is always `bluray`, never `blu-ray`.
- `remux` is a field of its own instead of a `source`. `BluRay.Remux` and
  `BDRemux` are now `bluray` and `true`. `source` is empty for a name that only
  says `Remux`.
- `container` is always in lower case.
- `hdrTypes` no longer contains `hdr` when the name has it in lower case. `hdr` is
  still `true` for it.
- Packs of several seasons are `"tv"`, not a movie.

`Scan` can't read JSON stored by v0.5, because of the numeric `contentType`.
Parse the names again, or convert the stored JSON first: `0` is `"tv"`, `1` is
`"movie"` and `2` is `"unknown"`, and `episode` becomes a list in `episodes`.

### Breaking: command line

- Flags go before the name: `tnp -debug <name>`.

### Added

- An MIT license.
- Support for Go 1.22 and later. v0.5 needed Go 1.25.
- `ParseDetailed` also returns which part of the name each value came from.
- Episode ranges and lists, such as `S01E01-E03` and `S01E01E02`, and episode
  numbers of four digits.
- Mixes of season lists and ranges, such as `S01, S03-S05`.
- Seasons written as `Series 2` or `Seizoen 4`, episodes without a season such as
  `E01`, and episode ranges in brackets such as `(01-12)`.
- `retail` is detected.
- `BD` and `AHDTV` are read as sources, and `DDPA` as `dd+` with Atmos.
- More codecs, containers, HDR types, color depths and languages.
- Tags separated by underscores, as in `720p_hdtv_x264`.

### Fixed

- An unsupported resolution such as `1920x800` no longer hides a supported one.
- `ep` inside a word, as in `Keep.12.Going`, is no longer an episode.
- Only 1900 to 2039 count as years, so `Blade.Runner.2099` keeps its number. A
  number right after the codec is the group, as in `x264-1920`.
- Release info in brackets is no longer part of the title, as in
  `Nichijou (Coalgirls BD 1080p)`.
- The audio codec is found when it's joined to the channels, as in `FLAC2.0`.
- Groups no longer keep a closing bracket, and `FTW-HD` is read whole.
- Hyphenated titles such as `Spider-Man` are no longer read as a group.
- Language words stay in the title, as in `The.French.Dispatch`.
- A title that starts with a word such as `Proper` or `Extended` is no longer
  empty, as in `Proper.Manners.2019`.
