package strategies

type TitForTat struct{}

func (a TitForTat) Name() string {
	return "TitForTat"
}

func (a TitForTat) NextMove(historySelf, historyEnemy []Move) Move {
	if len(historySelf) == 0 {
		return Cooperate
	}
	return historyEnemy[len(historyEnemy)-1]
}
