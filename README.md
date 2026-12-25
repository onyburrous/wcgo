# wcgo

Counts unique words in a text file and prints the heaviest hitters first.
Go stdlib only, no cgo, one static binary.

## Quick start

    go build -o wcgo .
    ./wcgo notes.txt --top 5

    $ printf 'the quick the lazy the end\n' > sample.txt
    $ ./wcgo sample.txt --top 2
         3  the
         1  end

## Flags

| Flag | Default | Meaning |
| --- | --- | --- |
| `--top N` | `10` | Words to print; `0` prints every word. |
| `--serve ADDR` | empty | Serve JSON counts on ADDR instead of printing. |
| `-h` | | Print usage and exit 0. |

The only positional argument is the path to a UTF-8 text file.
`--top 0` is the same as asking for the full table; nothing is truncated.

## Normalization

- lowercased before counting
- split on everything except letters, digits, `'` and `-`
- leading and trailing `'`/`-` stripped
- ties broken alphabetically

## HTTP mode

    ./wcgo notes.txt --serve 127.0.0.1:8080
    curl 'http://127.0.0.1:8080/words?top=2'

    [{"word":"the","count":3},{"word":"end","count":1}]

`GET /words` takes an optional `top` (positive integer). Unknown paths
return 404, other methods 405, a malformed `top` 400. The response is a
JSON array of objects with `word` and `count` keys.

## Exit codes

| Code | Reason |
| --- | --- |
| 0 | success, including `-h` |
| 1 | bad flags, unreadable file, or listener error |

## Tests

    go test ./...
    go vet ./...

Source: https://github.com/onyburrous/wcgo
