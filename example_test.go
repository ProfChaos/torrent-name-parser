package torrentparser_test

import (
	"fmt"

	tnp "github.com/ProfChaos/torrent-name-parser"
)

func ExampleParse() {
	torrent := tnp.Parse("blade.runner.2049.2017.2160p.uhd.bluray.x265-terminal.mkv")

	fmt.Println(torrent.Title)
	fmt.Println(torrent.ContentType, torrent.Year, torrent.Resolution, torrent.Source, torrent.Codec)
	// Output:
	// blade runner 2049
	// Movie 2017 2160p bluray x265
}

func ExampleParseDetailed() {
	_, matches := tnp.ParseDetailed("The.Bear.S03E01.1080p.WEB.H264-SuccessfulCrab")

	for _, m := range matches {
		fmt.Printf("%-10s %v\n", m.Field, m.Value)
	}
	// Output:
	// title      The Bear
	// seasons    [3]
	// episodes   [1]
	// resolution 1080p
	// source     web
	// codec      h264
	// group      SuccessfulCrab
}
