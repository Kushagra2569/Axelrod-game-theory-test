package strategies

type Alternate struct{}

func (a Alternate) Name() string {
	return "Alternate"
}

func (a Alternate) NextMove(historySelf, historyEnemy []Move) Move {
	if len(historySelf) == 0 {
		return Defect
	}
	if historySelf[len(historySelf)-1] == Cooperate {
		return Defect
	} else {
		return Cooperate
	}
}
