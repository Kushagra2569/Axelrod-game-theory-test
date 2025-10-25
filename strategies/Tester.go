package strategies

type Tester struct{}

func (a Tester) Name() string {
	return "Tester"
}

func (a Tester) NextMove(historySelf, historyEnemy []Move) Move {
	if len(historySelf) == 0 {
		return Defect
	}
	if len(historySelf) == 1 {
		return Cooperate
	}
	if historyEnemy[1] == Defect {
		return historyEnemy[len(historyEnemy)-1]
	}
	if len(historySelf)%2 == 0 {
		return Cooperate
	} else {
		return Defect
	}
}
