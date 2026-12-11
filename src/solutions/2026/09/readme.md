# Day 9: Peaceful Parlor

[https://adventofcode.com/2026/day/9](https://adventofcode.com/2026/day/9)

## Part 1

Every trace connects in exactly two directions, and neighboring tiles always have to agree—either both connect across their shared edge, or neither does (board edges and `#` obstructions never connect).

Repeatedly scan every damaged tile (`.`) and test which of the six shapes (`|`, `-`, `F`, `7`, `L`, `J`) match all of its already-known neighbors. Whenever only one shape fits, fill it in and keep scanning until nothing else is forced, then add up the print times of all known tiles.

## Part 2

Checking neighbors alone still leaves some tiles with more than one valid shape, because Part 2 adds one big rule: all traces on the board must form **one single closed loop**, not several separate loops.

Build on the Part 1 deduction loop with two additions:

- **Block small loops early:** Before allowing a shape on a tile, follow any connected trace chains out from it. If placing that shape would close a loop using fewer than the total number of trace tiles on the board, rule it out.
- **Guess and backtrack when stuck:** When no tile is forced to a single shape, pick the damaged tile with the fewest remaining choices (to keep the search small), try each choice on a copy of the board, and run deduction again until every tile is filled in.
