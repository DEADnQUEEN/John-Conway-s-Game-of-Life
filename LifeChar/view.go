package LifeChar

import (
	"fmt"
	"github.com/gosuri/uilive"
	"io"
	"time"
)

type View struct {
	width  int
	height int
	Title  string

	mainLine *uilive.Writer
	lines    *[]*io.Writer

	chars *[]*[]*LifeGame

	interval time.Duration
}

func (v *View) setUp(placeAt func(row int, column int) bool) {
	v.mainLine = uilive.New()
	v.mainLine.RefreshInterval = v.interval

	var lines = make([]*io.Writer, v.height)
	var charMap = make([]*[]*LifeGame, v.height)

	for row := 0; row < v.height; row++ {
		var line = v.mainLine.Newline()
		lines[row] = &line

		var charList = make([]*LifeGame, v.width)

		for column := 0; column < v.width; column++ {
			var state = placeAt(row, column)
			var ch = CreateLifeGame(state)
			charList[column] = &ch
		}
		charMap[row] = &charList
	}
	fmt.Println("-----------")
	for row := 1; row < len(charMap); row++ {
		for column := 1; column < len(*charMap[row]); column++ {
			(*charMap[row])[column].AddNeighbour((*charMap[row-1])[column])
			(*charMap[row])[column].AddNeighbour((*charMap[row])[column-1])
			(*charMap[row])[column].AddNeighbour((*charMap[row-1])[column-1])
			(*charMap[row-1])[column].AddNeighbour((*charMap[row])[column-1])
		}
	}

	for row := 1; row < len(charMap); row++ {
		(*charMap[row])[0].AddNeighbour((*charMap[row-1])[0])
	}

	for column := 1; column < len(*charMap[0]); column++ {
		(*charMap[0])[column].AddNeighbour((*charMap[0])[column-1])
	}

	v.lines = &lines
	v.chars = &charMap
	v.mainLine.Start()
}

func (v *View) Tick() {
	_, _ = fmt.Fprintln(v.mainLine, v.Title+":")
	for lineIndex, line := range *v.lines {
		for _, char := range *(*v.chars)[lineIndex] {
			char.Tick()
			_, _ = fmt.Fprintf(*line, "%c", char.GetChar())
		}
		_, _ = fmt.Fprintln(*line)
	}
	time.Sleep(v.interval / 2)
	for lineIndex := range *v.lines {
		for _, char := range *(*v.chars)[lineIndex] {
			char.Update()
		}
	}

	time.Sleep(v.interval / 2)
}

func CreateGame(placeFunction func(row int, column int) bool, width int, height int, interval time.Duration, title string) *View {
	var game = View{
		height:   height,
		width:    width,
		interval: interval,
		Title:    title,
	}

	game.setUp(placeFunction)

	return &game
}
