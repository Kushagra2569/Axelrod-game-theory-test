package strategies

type Freidman struct{}

func (a Freidman) Name() string {
	return "Freidman"
}

func (a Freidman) NextMove(historySelf, historyEnemy []Move) Move {
	if len(historySelf) == 0 {
		return Cooperate
	}
	if historySelf[len(historySelf)-1] == Defect {
		return Defect
	}
	if historyEnemy[len(historyEnemy)-1] == Defect {
		return Defect
	} else {
		return Cooperate
	}
}
