package strategies

import "math/rand"

type Joss struct {
}

func (a Joss) Name() string {
	return "Joss"
}

func (a Joss) NextMove(historySelf, historyEnemy []Move) Move {
	if len(historySelf) == 0 {
		return Cooperate
	}
	if rand.Float64() < 0.1 {
		return Defect
	}

	return historyEnemy[len(historyEnemy)-1]
}
