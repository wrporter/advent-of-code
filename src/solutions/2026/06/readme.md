# Day 6: Obscured Airfield

[https://adventofcode.com/2026/day/6](https://adventofcode.com/2026/day/6)

## Part 1

The input only tells you which lights are wired together, not where any light sits on the square grid. The trick to unfolding it is that the four corners of a square grid are the only lights with exactly 2 wires.

Pick any corner as `(0, 0)` and find the shortest wire distance from it to every other light. The closest other corner must be an adjacent corner at `(0, edgeLength)`—find the distance from that corner to every light, too. Since grid distance from `(0, 0)` is `x + y` and from `(0, edgeLength)` is `x + (edgeLength - y)`, adding and subtracting those two distances gives every light's exact `(x, y)` coordinates. From there, the answer is the light at `(edgeLength / 2, edgeLength / 2)`.

## Part 2

Using the `(x, y)` coordinates from Part 1 gives you the right shape, just possibly rotated, flipped, and shifted from where the real airfield grid sits.

A square only has 8 possible rotations and flips. Try all 8: use the first anchor light (`1`) to work out the shift needed to land it on its target coordinates, check whether that same rotation/flip and shift puts the other anchor lights (`2` and `3`) in their exact target spots, and once you find the match, apply it to light `2026`.
