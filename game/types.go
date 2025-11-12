package game

type Direction int

const (
	Stay Direction = iota
	Up
	Down
	Left
	Right
)

func (d Direction) Delta(width int) int {
	switch d {
	case Up:
		return -width
	case Down:
		return width
	case Left:
		return -1
	case Right:
		return 1
	default:
		return 0
	}
}

type Thing interface {
	Rune() rune
}

type Movable interface {
	Thing
	NextMove(*Game, int) Direction
	Consume(Thing) (Thing, error)
}
