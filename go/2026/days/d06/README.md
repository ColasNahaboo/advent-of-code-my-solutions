# Advent of code challenge 2026, in GO, day d06

[Problem statement](puzzle.txt) - [web origin](https://adventofcode.com/2026/day/6)

Key insight: All the lights are connected to its neighbors, so we can identify the lights position from the number of their connections: 2 for corners, 3 for sides, 4 for middle.

Data structure / approach: we thus find corners, and then trace the 2 sides starting from it. We mask them, and repeat the operation form the new inside corner, peeling the grib like an onion, to place the lights on the grid

Complexity: The hard part was figuring the structrue of the input, and that all thelights were connected. The coding itself was error prone due to the risk of incrementing indexes by a bit more or less

Gotchas / assumptions: 

