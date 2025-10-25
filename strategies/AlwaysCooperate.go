package strategies

type AlwaysCooperate struct {}

func (a AlwaysCooperate) Name() string {
	return "Always Cooperate"
}

func (a AlwaysCooperate) NextMove (historySelf, historyEnemy []Move) Move {
	return Cooperate
}
