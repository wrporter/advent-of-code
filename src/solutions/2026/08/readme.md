# Day 8: Word Pass

[https://adventofcode.com/2026/day/8](https://adventofcode.com/2026/day/8)

## Part 1

The password starts early enough in the extended string that you can just run the algorithm step by step—grabbing the `N` letters starting at position `N`, reversing them, and appending them to the end—until the string is long enough to slice out the password.

## Part 2

Adding `100,000,000,000,000` to the password start makes building the string impossible—it would take far more memory and time than any computer has.

Instead, find each letter of the password **one position at a time by tracing it backwards** to the original seed. Step 1 appends 1 letter, step 2 appends 2 letters, step 3 appends 3, and so on, so the total number of letters appended before step `n` is `n * (n - 1) / 2`. Given any position past the seed, a quick square root tells you which step `n` wrote that letter and where inside that reversed chunk it landed. From there, you can compute the exact earlier position it was copied from and jump straight back to it—repeating that jump until the position lands inside the original seed.
