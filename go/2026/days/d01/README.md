# Advent of code challenge 2026, in GO, day d01

[Problem statement](puzzle.txt) - [web origin](https://adventofcode.com/2026/day/1)

Key insight: the three most/least common IDs → count with a map, sort by count.

Data structure / approach:  map[int]int of counts → slice of {id, count} → sort.

Complexity: O(n) parse + O(k log k) sort, k = distinct IDs.

Gotchas / assumptions: AoC uniqueness guarantees no tie straddles the 3rd/4th rank; map iteration order is random so the result relies on that contract.
