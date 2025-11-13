package main

import (
	"fmt"
)

var offsets = [8][2]int{
	{-1,-1}, {0, -1}, {1,-1},
	{-1, 0},          {1, 0},
	{-1, 1}, {0,  1}, {1, 1},
}

type Grid struct {
	Cells [][]*Cell
	W int
	H int
}

func (g *Grid) Update() {
	newCells := make([][]*Cell, g.H)

	for y, oldRow := range g.Cells {
		var newRow []*Cell

		for x, oldCell := range oldRow {
			newCell := &Cell{Alive: false}

			aliveAround := 0

			for _, offset := range offsets {
				if g.IsAlive(x + offset[0], y + offset[1]) {
					aliveAround += 1
				}
			}

			// fmt.Printf("Alive: %v", aliveAround)
			// panic("stop here")

			if oldCell.Alive {
				if aliveAround == 2 || aliveAround == 3 {
					newCell.Alive = true
				}
			}

			if !oldCell.Alive {
				if aliveAround == 3 {
					newCell.Alive = true
				}
			}

			newRow = append(newRow, newCell)
		}

		newCells[y] = newRow
	}

	g.Cells = newCells
}

func (g *Grid) IsAlive(x, y int) bool {
	cell := g.Get(x, y)

	if cell == nil {
		return false
	}


	return cell.Alive
}

func (g *Grid) Get(x, y int) *Cell {
	if x < 0 || x > g.W - 1 || y < 0 || y > g.H - 1 {
		return nil
	}

	return g.Cells[y][x]
}

func (g *Grid) Print() {
	for _, row := range g.Cells {
		for _, cell := range row {
			if (cell.Alive) {
				fmt.Print("🟢")
			} else {
				fmt.Print("⚫")
			}
		}
		fmt.Print("\n")
	}	
}


