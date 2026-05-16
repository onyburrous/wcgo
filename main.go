// Command wcgo prints the most frequent words in a text file.
package main

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"os"

	"github.com/onyburrous/wcgo/internal/count"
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
		if errors.Is(err, flag.ErrHelp) {
			return nil
		}
		return err
	}
	if fs.NArg() != 1 {
		return errors.New("usage: wcgo <file.txt> [--top N]")
	}
	if *top < 0 {
		return errors.New("--top must be zero or greater")
	}
	data, err := os.ReadFile(fs.Arg(0))
	if err != nil {
		return err
	}
	counts := count.Frequencies(string(data))
	limit := *top
	if limit == 0 {
		limit = -1
	}
	for _, entry := range count.Top(counts, limit) {
		if _, err := fmt.Fprintf(out, "%6d  %s\n", entry.Count, entry.Word); err != nil {
			return err
		}
	}
	return nil
}
