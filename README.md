# wordsplit

A tiny word game: give each letter its alphabet value (A=1, B=2 … Z=26), then try to split the letters of a word into two groups of **equal value**. Rearranging letters is allowed.

```
TRAVEL
T + R + A = 20 + 18 + 1 = 39
V + E + L = 22 +  5 + 12 = 39
TRA / VEL = 39 / 39   ✓ clean split
```

Once split, rearrange each group so the highest-value letters sit at the ends and lower-value letters move toward the middle — that rearranged form is the finished artifact.

Used in the wild here: [Idle Loops on brimside.com](https://brimside.com/idle-loops/).

## Scoring

| Score | Meaning |
|-------|---------|
| 0 | No exact split possible |
| 1 | Exact value split possible (after rearranging) |
| 2 | Exact split with the same number of letters on each side |
| 3 | Exact split, equal letter counts, already in final form (no rearrangement needed) |

Full rules: [`rules.md`](rules.md).

## CLI (`main.go`)

Scores words from a file or stdin.

```sh
# score a wordlist, only show clean splits
go run main.go -f words.txt -min-score 2

# pipe from stdin
echo "travel" | go run main.go
```

Flags:

- `-f <file>` — read words from a file (default: stdin)
- `-min-score <n>` — only print words scoring at least `n`

## Web widget (`widget.html`)

A self-contained HTML/CSS/JS version of the scorer — one `#ws`-scoped `<div>` with inline styles and an IIFE script, no dependencies (Merriweather pulled from Google Fonts).

Drop the whole file into a [Ghost](https://ghost.org) **HTML card** (or any page) to get an interactive splitter. Type a word, hit **Split**, see the grouping, per-letter values, and score.
