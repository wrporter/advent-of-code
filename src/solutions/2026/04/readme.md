# Day 4: Perilous Pier

[https://adventofcode.com/2026/day/4](https://adventofcode.com/2026/day/4)

## Part 1

For each barcode, search for the shortest repeating instruction list from left to right. When a position is a `?`, try each of the six colors recursively and check whether repeating the current prefix matches the whole barcode (treating `?` as a wildcard). Any path already at least as long as the shortest match found so far gets skipped.

## Part 2

Joining all the lines into one giant barcode means there are way too many `?` wildcards to guess colors for—recursively trying all six colors at each `?` would take forever.

Instead of searching for the pattern itself, **test pattern lengths `1, 2, 3, ...` one by one**. A length `L` works whenever every position that lands on the same slot of the repeating pattern (positions `r`, `r + L`, `r + 2L`, ...) agrees on one color, ignoring `?`. You never have to pick colors for `?` at all: just scan each slot `r` from `0` to `L - 1` and check whether two known colors disagree. The first `L` with no conflicts is the answer.
