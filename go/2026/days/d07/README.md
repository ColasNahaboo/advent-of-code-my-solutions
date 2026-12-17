# Advent of code challenge 2026, in GO, day d07

[Problem statement](puzzle.txt) - [web origin](https://adventofcode.com/2026/day/7)

Key insight: 
- Part 1 is simple: just computing the rules computes SHOVEL
- Part 2 cannot be solved this way. X is part of dependant equations, something like:
```
X is between Y and 2,3
Y is between X and 4,5
```

"Z is between X and Y" means `2*Z = X Y`
So we must solve the linear equations:
```
2x -y = 2,3
-x +2y = 4,5
```

Last year, in day 10 I used Z3, a real solver. This year I decided to code a simple solver that could be useful for these kind of problems, with integer values, so avoiding the rounding problems of a floats used in general solvers. It is in solver-int.go.

Data structure / approach: 

- a first attempt in `legacy/d07-ids.go` used my traditionala pproach of using interget IDs to represent objects, that eased primitive debugging. But I switched to using obejct pointers everywhere, whith String() methods so that they display naturally with human-readable forms

- I keep for reference my attempt that worked for part 1 to fire forward the rules in `legacy/d07-rules.go` but it does not work for part 2

- So I just parsed the rules and fed them to `solver-linear-int.go`

Complexity: 

- hard if trying to solve by hand. Simple if recognizing these are diophantane equations, and use an existing solver on them.

Gotchas / assumptions: 

