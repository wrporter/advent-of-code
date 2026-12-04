\--- Day 3: Foggy Forest ---
----------

The train comes to a stop in a large, misty forest. The Elves are here for *petrichor*, and they need the highest quality petrichor possible. The best petrichor comes from natural forests, but the Elves are having trouble remembering whether this part of the forest is [natural](https://en.wikipedia.org/wiki/Old-growth_forest) or [artificial](https://en.wikipedia.org/wiki/Tree_plantation).

The local [afforestation](https://en.wikipedia.org/wiki/Afforestation) protocols call for trees in artificial forests to be somewhat evenly spaced, causing them to sometimes appear in predictable arrangements. Even if the forest has been left unattended for a while, these predictable arrangements can sometimes still be detected.

That's where you come in. The Elves hand you a map of all of the trees in the area (your puzzle input).

The map is a grid where each position either contains a tree (`#`) or just ground (`.`). Your job is to count the number of times that four trees occur exactly at the four corners of a grid-aligned [square](https://en.wikipedia.org/wiki/Square).

For example, each of these small maps contains one square:

```
#...#
.....
.....
.....
#...#

```

```
.#..#
.....
.....
.#..#
.....

```

```
.....
.....
.##..
.##..
.....

```

```
#.###
.##.#
##.##
.#.#.
.##.#

```

These maps each contain two squares:

```
#..#
.##.
.##.
#..#

```

```
#...#
.....
..#.#
.....
#.#.#

```

```
#...#..
.......
..#...#
.......
#...#..
.......
..#...#

```

```
.##..
.##.#
.....
#.##.
..##.

```

This map contains `*5*` squares (four small and one large):

```
#.#.#
.....
#.#.#
.....
#.#.#

```

This map contains `*30*` squares:

```
#####
#####
#####
#####
#####

```

Analyze your map of all the trees in the area. *How many squares does the map contain?*

Your puzzle answer was `267`.

\--- Part Two ---
----------

As you're finishing your analysis, one of the Elves points out that the local afforestation protocols don't actually require that the trees be planted in a grid-aligned way. The resulting squares might be *rotated*!

Your job is once again to count squares, but now, you'll need to include squares at any rotation. For example, these maps each contain one square:

```
#...#
.....
.....
.....
#...#

```

```
.#...
....#
.....
#....
...#.

```

```
..#..
.....
#...#
.....
..#..

```

```
....#..
.......
#......
.......
......#
.......
..#....

```

These maps each contain `*6*` squares (four small squares, a medium square, and a large square):

```
#..#..#
.......
.......
#..#..#
.......
.......
#..#..#

```

```
..#....
....#..
.#....#
...#...
#....#.
..#....
....#..

```

This map contains `*5*` squares:

```
#.###
.##.#
##.##
.#.#.
.##.#

```

This map contains `*196*` squares:

```
#######
#######
#######
#######
#######
#######
#######

```

Analyze your map again. Allowing for rotated squares, *how many squares does the map contain?*

Your puzzle answer was `893`.

Both parts of this puzzle are complete! They provide two gold stars: \*\*

At this point, you should [return to your Advent calendar](/2026) and try another puzzle.

If you still want to see it, you can [get your puzzle input](3/input).

You can also [Shareon [Bluesky](https://bsky.app/intent/compose?text=I%27ve+completed+%22Foggy+Forest%22+%2D+Day+3+%2D+Advent+of+Code+2026+%23AdventOfCode+https%3A%2F%2Fadventofcode%2Ecom%2F2026%2Fday%2F3) [Twitter](https://twitter.com/intent/tweet?text=I%27ve+completed+%22Foggy+Forest%22+%2D+Day+3+%2D+Advent+of+Code+2026&url=https%3A%2F%2Fadventofcode%2Ecom%2F2026%2Fday%2F3&related=ericwastl&hashtags=AdventOfCode) [Mastodon](javascript:void(0);)] this puzzle.