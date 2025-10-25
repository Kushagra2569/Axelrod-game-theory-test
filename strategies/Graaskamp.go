package strategies

type Graaskamp struct{}

func (a Graaskamp) Name() string {
	return "Graaskamp"
}

//start with Cooperate, every 50 rounds defect to test opponent, if opponent uses too much defect go all defect
//otherwise play tit for tat
func (a Graaskamp) NextMove(historySelf, historyEnemy []Move) Move {
	round := len(historySelf)

	if round == 0 {
		return Cooperate
	}

	defects := 0

	for _, v := range historyEnemy {
		if v == Defect {
			defects++
		}
	}

	ratio := float64(defects) / float64(round)
	if ratio > 0.5 {
		return Defect
	}

	if round%50 == 0 {
		return Defect
	}

	return historyEnemy[len(historyEnemy)-1]
}
