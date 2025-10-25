package strategies

type Axelrod struct{}

func (a Axelrod) Name() string {
	return "Axelrod"
}

//Axelrods sample stratey essentially tit for two tats
func (a Axelrod) NextMove(historySelf, historyEnemy []Move) Move {
	if len(historySelf) == 0 {
		return Cooperate
	}
	if len(historyEnemy) >= 2 {
		if historyEnemy[len(historyEnemy)-1] == Defect && historyEnemy[len(historyEnemy)-2] == Defect {
			return Defect
		}
	}
	return Cooperate
}
