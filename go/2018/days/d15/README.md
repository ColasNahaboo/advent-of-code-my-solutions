# Advent of code challenge 2018, in GO, day d15

Problem input sizing: 32x32 grid, 20 Gnomes, 10 Elves. 

Pseudocode for part1:
- loop round:
  - loop units:
  - unit has no targets ==> end rounds
  - unit adj to a target ==> attack
  - unit get list of smallests adjacent-to-target paths
  - no paths to any adj ==> continue units
  - choose path(s) to adj square at the least reading-order
  - move one step on a path, with 1st square with the least reading-order
  - once on adj, choose the target with least hp (tied: reading order)
    ==> attack
  - attack:
    - removes attacker AP to target HP
    - if target HP <= 0 ==> dies: get removed
- end: nrounds * sum of all HPs
