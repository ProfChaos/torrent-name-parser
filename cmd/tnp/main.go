// Command tnp parses a torrent name and prints the result as JSON.
package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"strings"

	tnp "github.com/ProfChaos/torrent-name-parser"
)

func main() {
	debug := flag.Bool("debug", false, "show which part of the name each value came from")
	flag.Usage = func() {
		fmt.Fprintln(flag.CommandLine.Output(), "Usage: tnp [-debug] <torrent name>")
		flag.PrintDefaults()
	}
	flag.Parse()

	if flag.NArg() == 0 {
		flag.Usage()
		os.Exit(2)
	}
	// An unquoted name arrives as several arguments
	name := strings.Join(flag.Args(), " ")

	if *debug {
		if err := tnp.DebugParser(os.Stdout, name); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		return
	}

	b, err := json.Marshal(tnp.Parse(name))
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	fmt.Println(string(b))
}
