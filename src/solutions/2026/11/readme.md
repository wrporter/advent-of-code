# Day 11: Sprawling Warehouse

[https://adventofcode.com/2026/day/11](https://adventofcode.com/2026/day/11)

## Part 1

Start with `acc = 2026` and run through the instructions from top to bottom, applying each operation whenever its `if` condition (if it has one) is met.

## Part 2

Going forward doesn't work here because starting location IDs can be any whole number (even negative), and there are trillions of valid answers—far too many to test one by one.

Instead, **run the program backwards from `2026`**. Even though you don't know where to start at the top, you *do* know the exact single value at the bottom (`2026`), so you can undo each instruction from bottom to top to find every starting value that leads there.

Even going backwards, tracking individual numbers would still explode into trillions of values because each `if` instruction can turn one number into two possible previous numbers. To avoid that, **track ranges `[lo, hi]` instead of individual numbers**:

- **Math works on whole ranges at once:** Undoing `acc + X` slides the whole range down by `X`, and undoing `X - acc` flips the range around `X` (`[X - hi, X - lo]`). A group of consecutive numbers stays in one piece.
- **`if` instructions split a range in two:** When undoing an `if` instruction, a value could have come out of it in two ways—either it *skipped* the instruction (because the condition was false, leaving it unchanged) or it *ran* the instruction (so you undo the math and keep only the values that would have made the condition true).
- **Merge ranges after every step:** Without merging, splitting on every `if` would keep doubling the list of ranges. Sorting and combining any ranges that touch or overlap (like `[4, 5]` and `[6, 7]` into `[4, 7]`) keeps the list small even when it covers trillions of numbers.

Once you've worked all the way back to the first instruction, add up how many numbers are in each remaining range (`hi - lo + 1`).
