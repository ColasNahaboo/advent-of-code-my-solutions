# Advent of code challenge 2026, in GO, day d04

[Problem statement](puzzle.txt) - [web origin](https://adventofcode.com/2026/day/4)

Key insight: 

Lets look at barcode `o ? ? v ? ? ? y`.
It contains 3 different explicit bars codes: o v y
Thus a program must be at least of length 3.
If we look at programs of length 4,
Let's look at what instruction could be the 4th instr, the x at pos 3: `? ? ? x`
x must be OK for pos 3 and 7.

```
0 1 2 3 4 5 6 7
o ? ? v ? ? ? y
. . . x . . . x
```

This is impossible, x cannot be both v and y.
Thus a program cannot be of len 4.

More generally, for each  program lenth L, the last (Lth) instruction must fits with bars at barcode position L-1 (starting at 0) modulo L

And the same for the rest of the program: each instr at pos p, 0 <= p  < L, must fit all bars at pos p % L in the barcode

Data structure / approach: We represent  letters by their index in the string "roygbv", with -1 for "?"

Complexity: The naive approach of testing all combinations was already slow in part 1, but exploded in part 2

Gotchas / assumptions: 

