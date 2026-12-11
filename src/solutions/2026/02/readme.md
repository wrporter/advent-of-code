# Day 2: Fulminating Farmland

[https://adventofcode.com/2026/day/2](https://adventofcode.com/2026/day/2)

## Part 1

Give each of the six colors a position in the repeating `roygbv` cycle. Starting at `r`, step through the program and add the forward distance to the next color—if the next color is the same as or behind the current one in the cycle, add `6` to wrap around to the next copy of it.

## Part 2

You don't need to build the rearranged string one letter at a time. Since moving from a color to the *same* color always travels the maximum possible distance (`6`), the best move once you're on a color is to use up every remaining copy of it right away.

From there, count how many times each color appears and repeat until all colors are used:

- **Burn all copies of the current color:** Each repeat adds `6` to the total distance.
- **Jump to the farthest unused color:** Pick whichever remaining color has the largest forward distance from the current one, add that step, and move there.
