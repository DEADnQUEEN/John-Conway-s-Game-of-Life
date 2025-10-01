package LifeChar

var amountToBorn = 3
var minimumToLive = 2
var maximumToLive = 3

type LifeGame struct {
	currentState bool
	futureState  bool
	neighbours   []*LifeGame
}

func (l *LifeGame) GetChar() rune {
	if l.currentState {
		return 0x2586
	}
	return 0x0020
}

func (l *LifeGame) AddNeighbour(neighbour *LifeGame) {
	l.neighbours = append(l.neighbours, neighbour)
	neighbour.neighbours = append(neighbour.neighbours, l)
}

func (l *LifeGame) Tick() {
	var count = 0
	for _, neighbour := range l.neighbours {
		if neighbour.currentState {
			count++
		}
	}

	l.futureState = false
	if l.currentState && minimumToLive <= count && count <= maximumToLive {
		l.futureState = true
		return
	}

	if !l.currentState && count == amountToBorn {
		l.futureState = true
		return
	}
}

func (l *LifeGame) Update() {
	l.currentState = l.futureState
}

func CreateLifeGame(state bool) LifeGame {
	return LifeGame{state, state, make([]*LifeGame, 0, 8)}
}
