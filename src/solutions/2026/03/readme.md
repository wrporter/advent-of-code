# Day 3: Foggy Forest

[https://adventofcode.com/2026/day/3](https://adventofcode.com/2026/day/3)

## Part 1

Treat each tree (`#`) as the top-left corner of a square and try every side length `size` that fits inside the grid. Whenever the other three corners—`(x + size, y)`, `(x, y + size)`, and `(x + size, y + size)`—are also trees, count a square.

## Part 2

A tilted square doesn't line up with rows and columns, so a single side length isn't enough to describe it. Instead, treat each tree `(x, y)` as the **top corner** of a square and describe one side by a step `(dx, dy)` going down and to the right (`dy >= 1`, `dx >= 0`).

Rotating that same step 90 degrees gives the other side going down and to the left (`(-dy, dx)`), which fixes all four corners:

- Top: `(x, y)`
- Right: `(x + dx, y + dy)`
- Left: `(x - dy, y + dx)`
- Bottom: `(x + dx - dy, y + dy + dx)`

Because `dy >= 1` and `dx >= 0` always points strictly downward from a unique top corner (including straight squares when `dx == 0`), looping over those offsets finds every square—straight or rotated—exactly once without double-counting.
