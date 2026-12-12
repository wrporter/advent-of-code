# Day 12: Unfathomable Workshop

[https://adventofcode.com/2026/day/12](https://adventofcode.com/2026/day/12)

## Part 1

You can't build the fully expanded map and search it directly. Starting from room `T`, expanding recursively 8 times, and then deploying every room in mundane mode turns a 19×19 layout into a grid over 6 trillion tiles wide on each side.

Instead, **collapse each room type down to the distances between its 4 doorways** and work bottom-up, one expansion level at a time. Every mundane room has a single doorway in the middle of its top, bottom, left, and right walls. When you tile rooms into a larger recursive room, each outer edge ends up with multiple openings, but every opening except the center one leads into a dead-end pocket that can't reach any other outside doorway of that room. Place two big rooms side by side and those dead-end pockets just meet each other and stay sealed off—so at every level, only the 4 center doorways on each side ever carry a path through a room.

That lets you build the doorway distance tables one level at a time:

- **Level 0 (mundane mode):** For each room type, run a breadth-first search from each of its 4 doorways to find the shortest path to the other 3.
- **Recursive expansions (levels 1 through 8):** Treat each room's recursive grid as a small weighted graph where every cell has 4 doorway nodes. Crossing through a cell costs the doorway-to-doorway distance from the previous level, and stepping across a wall into a neighboring cell costs `1`. Run Dijkstra's algorithm from the room's outer center doorways to build its 4-doorway distance table for the new level.
- **Final crossing (level 9):** Run Dijkstra's algorithm one last time on room `T`, from its center left doorway to its center right doorway.

## Part 2

Day 12 is the final day of the event, so there's no second puzzle—once you've collected all the other stars, you get the last one for free.

Merry Christmas!
