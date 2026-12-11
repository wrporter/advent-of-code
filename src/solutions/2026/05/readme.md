# Day 5: Rhythmic Factory

[https://adventofcode.com/2026/day/5](https://adventofcode.com/2026/day/5)

## Part 1

Start at `0` and explore outward one button press at a time (breadth-first search), stopping after 3 presses. Keep a set of numbers you've already seen so you never count or re-explore the same number twice, and add up every distinct number you reach.

## Part 2

Without a press limit, the search could normally run forever—except the microwave's 4-digit screen caps every number at `9999`, so there are at most `10,000` numbers that can ever appear. Run the exact same breadth-first search with no press limit, skipping any button press that goes past `9999` and any number already seen, and add up every number you reach.
