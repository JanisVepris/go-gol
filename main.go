package main

import (
	"fmt"
	"os"
	"os/exec"
	"strings"
	"time"
)

type (
	Row  []rune
	Grid []Row
)

var offsets = [8][2]int{
	// top
	{-1, -1},
	{0, -1},
	{1, -1},
	// sides
	{-1, 0},
	{1, 0},
	// bottom
	{-1, 1},
	{0, 1},
	{1, 1},
}

var (
	Height = 0
	Width  = 0
	counts [][]uint8
)

func main() {
	input := `
	........................#......................
	.........................#..............#......
	..###..................###...............#.....
	.......................................###.....
	.................................#.............
	..................#...............#............
	...................#............###............
	.................###...........................
	.....###.......................................
	.....#.#........................#..............
	.....###.........................#.............
	.....###.......................###.....#.......
	.....###................................#......
	.....###.................#............###......
	.....#.#................#......................
	.....###................###....................
	........................................#......
	.........................................#.....
	.......................................###.....
	..........###...###............................
	...............................................
	........#....#.#....#..........................
	........#....#.#....#..........................
	........#....#.#....#..........................
	..........###...###............................
	...............................................
	..........###...###............................
	........#....#.#....#..........................
	........#....#.#....#..........................
	........#....#.#....#..........................
	...............................................
	..........###...###............................
	...............................................
	...........................#######.#####.......
	...............................................
	...............................................
	`

	grid := transform(input)
	gridNext := transform(input)

	Height = len(grid)
	Width = len(grid[0])

	counts = make([][]uint8, Height)
	for y := range counts {
		counts[y] = make([]uint8, Width)
	}

	clear()
	print(grid)

	for {
		time.Sleep(100 * time.Millisecond)
		update(&grid, &gridNext)
		clear()
		print(grid)
	}
}

func clear() {
	cmd := exec.Command("clear")
	cmd.Stdout = os.Stdout
	cmd.Run()
}

func transform(input string) Grid {
	lines := strings.Split(strings.TrimSpace(input), "\n")

	cells := make([]Row, len(lines))

	for y, line := range lines {
		trimmedLine := strings.TrimSpace(line)

		if trimmedLine == "" {
			continue
		}

		var row Row

		for _, r := range trimmedLine {
			row = append(row, r)
		}

		cells[y] = row
	}

	return cells
}

func update(grid *Grid, gridNext *Grid) {
	g := *grid
	gn := *gridNext

	for y, r := range counts {
		for x := range r {
			counts[y][x] = 0
		}
	}

	for y, oldRow := range g {
		for x, oldCell := range oldRow {
			if oldCell != '#' {
				continue
			}

			for _, offset := range offsets {
				nx := x + offset[0]
				ny := y + offset[1]

				if nx >= 0 && nx < Width && ny >= 0 && ny < Height {
					counts[ny][nx]++
				}
			}
		}
	}

	// 3) apply Game of Life rules using cached counts
	for y, oldRow := range g {
		countRow := counts[y]
		for x, oldCell := range oldRow {
			liveNeighbors := countRow[x]

			if oldCell == '#' && (liveNeighbors == 2 || liveNeighbors == 3) {
				gn[y][x] = '#'
			} else if oldCell == '.' && liveNeighbors == 3 {
				gn[y][x] = '#'
			} else {
				gn[y][x] = '.'
			}
		}
	}
	*gridNext = g
	*grid = gn
}

func print(g Grid) {
	for _, row := range g {
		for _, cell := range row {
			if cell == '.' {
				fmt.Print("◼️")
			} else {
				fmt.Print("🟩")
			}
		}

		fmt.Print("\n")
	}
}
