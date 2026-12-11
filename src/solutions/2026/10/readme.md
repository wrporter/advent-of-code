# Day 10: Icy Expanse

[https://adventofcode.com/2026/day/10](https://adventofcode.com/2026/day/10)

## Part 1

Each robot is in its own separate room with its own shelter (`S`), so robots never block each other. Run a breadth-first search from each robot (`@`) to its shelter to find its shortest path, add those distances together for the region, and multiply the totals across all regions.

## Part 2

In broadcast mode, every instruction moves *all* robots in a region at the same time, so you can't solve each robot on its own—you have to search over all robots' positions together. A plain breadth-first search would explore far too many combinations, so use **A\* search** guided by a tight lower-bound estimate of how many moves remain:

- **Precompute pairwise distances:** For each pair of robots, run a backwards breadth-first search starting from both robots in their shelters. That gives the exact fewest broadcast moves needed to get that pair home from any pair of positions.
- **Estimate using the slowest pair:** Getting every robot into a shelter takes at least as many moves as getting the hardest pair home (falling back to single-robot distances if a pair's table would be too large). Because this estimate is never too high, A\* skips huge chunks of the search space while still finding the shortest sequence of moves.
