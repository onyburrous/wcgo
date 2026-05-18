// Command wcgo prints the most frequent words in a text file.
package main

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"net/http"
	"os"
	"time"

	"github.com/onyburrous/wcgo/internal/api"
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
	serve := fs.String("serve", "", "serve JSON counts on this address instead of printing")
	if err := fs.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return nil
		}
		return err
	}
	if fs.NArg() != 1 {
		return errors.New("usage: wcgo <file.txt> [--top N] [--serve ADDR]")
	}
	if *top < 0 {
		return errors.New("--top must be zero or greater")
	}
	data, err := os.ReadFile(fs.Arg(0))
	if err != nil {
		return err
	}
	counts := count.Frequencies(string(data))
	if *serve != "" {
		return listen(*serve, counts)
	}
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

func listen(addr string, counts map[string]int) error {
	srv := &http.Server{
		Addr:              addr,
		Handler:           api.New(counts),
		ReadHeaderTimeout: 5 * time.Second,
	}
	fmt.Fprintln(os.Stderr, "wcgo: serving on", addr)
	return srv.ListenAndServe()
}
