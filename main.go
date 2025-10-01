package main

import (
	"Life/LifeChar"
	"math/rand"
	"time"
)

func main() {
	var f = func(row int, column int) bool {
		return rand.Int31n(2) == 1
	}

	var game = LifeChar.CreateGame(
		f,
		10,
		10,
		time.Second,
		"Life",
	)
	for i := 0; i < 10; i++ {
		game.Tick()
	}
}
