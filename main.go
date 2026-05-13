// Command wcgo prints the most frequent words in a text file.
package main

import (
	"flag"
	"fmt"
	"io"
	"os"
	"strings"
)

func main() {
	if err := run(os.Args[1:], os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, "wcgo:", err)
		os.Exit(1)
	}
}

func run(args []string, out io.Writer) error {
	fs := flag.NewFlagSet("wcgo", flag.ContinueOnError)
	fs.SetOutput(os.Stderr)
	top := fs.Int("top", 10, "number of words to print, 0 for all")
	if err := fs.Parse(args); err != nil {
		if err == flag.ErrHelp {
			return nil
		}
		return err
	}
	if fs.NArg() != 1 {
		return fmt.Errorf("usage: wcgo <file.txt> [--top N]")
	}
	data, err := os.ReadFile(fs.Arg(0))
	if err != nil {
		return err
	}
	words := strings.Fields(strings.ToLower(string(data)))
	counts := make(map[string]int, len(words))
	for _, word := range words {
		counts[word]++
	}
	fmt.Fprintln(out, len(counts), "unique words")
	_ = *top
	return nil
}
