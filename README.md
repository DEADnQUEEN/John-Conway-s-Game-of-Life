# John Conway's Game of Life
Golang version implementation the "John Conway’s Game of Life"
# Rules
Cell will be alive if:
1. cell is dead and 3 alive cells are nearby
2. cell is alive and 2-3 alice cells are nearby

otherwise cell would be dead

# Implementation
Main view created with update interval, field size and function which will set a live property to cell. Function must have 2 integer args to get row and column of cell.
By now width and height is required to calculations and string output
## Function
### Example
Function with 1-st row is alive cells
```go
func f(row int, column int) bool {
	if row == 0 {
		return true
    }
	return false
}
```
## Logic
Game is running step by step. Every step we are checking every cell for state and edit it using rules above. after every cell is checked new state must be set for every cell. Depends on previous calculations.
