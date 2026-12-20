# Torrent Name Parser

Torrent name parser in Go

Do feel free to create issues with sane names that fail to parse properly. To add one as a test case, add a line to [testdata/corpus.jsonl](testdata/corpus.jsonl).

## Usage

```sh
go get github.com/ProfChaos/torrent-name-parser
```

```go
package main

import (
  "fmt"

  tnp "github.com/ProfChaos/torrent-name-parser"
)

func main() {
  torrent := tnp.Parse("blade.runner.2049.2017.2160p.uhd.bluray.x265-terminal.mkv")

  fmt.Println(torrent.Title)
  fmt.Println(torrent.ContentType, torrent.Year, torrent.Resolution, torrent.Source, torrent.Codec)
}
```

Output:

```sh
blade runner 2049
Movie 2017 2160p bluray x265
```

`ParseDetailed` also returns which part of the name each value came from. A `Torrent` can be stored in a database column as JSON: it implements `sql.Scanner` and `driver.Valuer`.

### Binary

```bash
go install github.com/ProfChaos/torrent-name-parser/cmd/tnp@latest
```

```bash
tnp blade.runner.2049.2017.2160p.uhd.bluray.x265-terminal.mkv
```

<!-- begin:cli -->
```json
{"title":"blade runner 2049","alternativeTitle":"","contentType":"movie","year":2017,"resolution":"2160p","extended":false,"unrated":false,"proper":false,"repack":false,"convert":false,"hardcoded":false,"retail":false,"remastered":false,"remux":false,"region":"","container":"mkv","source":"bluray","codec":"x265","audio":"","channels":"","atmos":false,"group":"terminal","seasons":null,"episodes":null,"languages":null,"hdr":false,"hdrTypes":null,"colorDepth":"","date":""}
```
<!-- end:cli -->

#### Debug

If you want to check where in the name the parser found a certain value you can use the debug flag. This will highlight the text for each property.

```bash
tnp -debug blade.runner.2049.2017.2160p.uhd.bluray.x265-terminal.mkv
```

Output:

![Debug output with each match in its own color](docs/cli.svg)

## License

[MIT](LICENSE). Some regular expressions come from another project, see [THIRD_PARTY_NOTICES.md](THIRD_PARTY_NOTICES.md).
