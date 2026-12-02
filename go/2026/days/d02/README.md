# Advent of code challenge 2026, in GO, day d02

[Problem statement](puzzle.txt) - [web origin](https://adventofcode.com/2026/day/2)

Key insight: 
- as the waypoints pattern repeats and has only one of each color, we can pre-compute the step distance from only the (i, c) couple of the program instruction and color the robot is in
- waypoint color at position p is the color at position p % 6 in the pattern

Data structure / approach: 
- we precompute jump(i, c) giving the distance jumped when we see instruction i of a program at the color c of a waypoint. A 6x6 matrix we simple implement as a map of color pairs to the steps to advance

Complexity: simple

Gotchas / assumptions: none 

