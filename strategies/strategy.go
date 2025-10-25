package strategies

type Move int

const (
	Cooperate Move = iota
	Defect
)

type Strategy interface {
	Name() string
	NextMove(historySelf, historyEnemy []Move) Move
}
