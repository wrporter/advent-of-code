# Day 7: Lava Flows

[https://adventofcode.com/2026/day/7](https://adventofcode.com/2026/day/7)

## Part 1

Start at `SHOVEL` and follow its dependencies recursively (depth-first search) until you hit locations with known coordinates, caching each location once it's worked out. Starting from `SHOVEL` naturally skips all the unrelated instructions in the file.

## Part 2

Following dependencies one by one breaks down for `X` because the instructions can depend on each other in loops rather than forming a one-way chain back to known points.

Instead, treat every instruction as a pair of simple equations—one for the `x` coordinates and one for the `y` coordinates:

- `A is at x,y` becomes `A = x`
- `A is dx,dy from B` becomes `A - B = dx`
- `A is between B and C` becomes `2A - B - C = 0`

Because `x` and `y` never mix, you can solve the `x` system and the `y` system independently as linear equations and read off the coordinates of `X`.
