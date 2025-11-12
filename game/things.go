package game

type Player struct {
	score         int
	lives         int
	moveQueue     []Direction
	movesConsumed int
}

func NewPlayer() *Player {
	return &Player{
		lives: 3,
	}
}

func (p *Player) Rune() rune {
	return '🙂'
}

func (p *Player) NextMove(_ *Game, _ int) Direction {
	if len(p.moveQueue) == 0 {
		return Stay
	}
	dir := p.moveQueue[0]
	p.moveQueue = p.moveQueue[1:]
	return dir
}

func (p *Player) QueueMove(dir Direction) {
	p.moveQueue = append(p.moveQueue, dir)
}

func (p *Player) Consume(t Thing) (Thing, error) {
	switch obj := t.(type) {
	case *Diamond:
		p.score += obj.Points()
		return NewSpace(), nil
	case *Turf:
		p.score += obj.Points()
		return NewSpace(), nil
	case *Space:
		p.score += obj.Points()
		return obj, nil
	default:
		return nil, ErrIllegalMove
	}
}

func (p *Player) Score() int {
	return p.score
}

type PsychoKiller struct{}

func (k *PsychoKiller) Rune() rune {
	return '💀'
}

func (k *PsychoKiller) NextMove(g *Game, _ int) Direction {
	moves := []Direction{Up, Down, Left, Right, Stay}
	return moves[g.Rng.Intn(len(moves))]
}

func (k *PsychoKiller) Consume(t Thing) (Thing, error) {
	switch t.(type) {
	case *Player:
		return NewSpace(), nil
	case *Space:
		return t, nil
	default:
		return nil, ErrIllegalMove
	}
}

type Diamond struct {
	points int
}

func NewDiamond() *Diamond {
	return &Diamond{points: 30}
}

func (d *Diamond) Rune() rune {
	return '💰'
}

func (d *Diamond) NextMove(_ *Game, _ int) Direction {
	return Down
}

func (d *Diamond) Consume(t Thing) (Thing, error) {
	if space, ok := t.(*Space); ok {
		return space, nil
	}
	return nil, ErrIllegalMove
}

func (d *Diamond) Points() int {
	return d.points
}

type Boulder struct {
	velocity int
}

func (b *Boulder) Rune() rune {
	return '🪨'
}

func (b *Boulder) NextMove(g *Game, idx int) Direction {
	downIdx, downOK := g.moveIndex(idx, Down)
	if downOK {
		switch g.board[downIdx].(type) {
		case *Space:
			return Down
		case *Player, *PsychoKiller:
			return Down
		case *Boulder:
			tryRoll := func(dir Direction) Direction {
				sideIdx, sideOK := g.moveIndex(idx, dir)
				if !sideOK {
					return Stay
				}
				if _, sideSpace := g.board[sideIdx].(*Space); !sideSpace {
					return Stay
				}
				downSideIdx, downSideOK := g.moveIndex(sideIdx, Down)
				if !downSideOK {
					return Stay
				}
				if _, downSideSpace := g.board[downSideIdx].(*Space); !downSideSpace {
					return Stay
				}
				return dir
			}
			if dir := tryRoll(Right); dir != Stay {
				return dir
			}
			if dir := tryRoll(Left); dir != Stay {
				return dir
			}
		}
	}
	return Stay
}

func (b *Boulder) Consume(t Thing) (Thing, error) {
	switch obj := t.(type) {
	case *Space:
		b.velocity++
		return obj, nil
	case *Player, *PsychoKiller:
		if b.velocity >= 1 {
			b.velocity = 0
			return NewSpace(), nil
		}
		b.velocity = 0
		return nil, ErrIllegalMove
	default:
		b.velocity = 0
		return nil, ErrIllegalMove
	}
}

type Turf struct {
	points int
}

func NewTurf() *Turf {
	return &Turf{points: -2}
}

func (t *Turf) Rune() rune {
	return '░'
}

func (t *Turf) Points() int {
	return t.points
}

type Space struct {
	points int
}

func NewSpace() *Space {
	return &Space{points: -1}
}

func (s *Space) Rune() rune {
	return ' '
}

func (s *Space) Points() int {
	return s.points
}

type HWall struct{}

func (w *HWall) Rune() rune {
	return '🟫'
}

type VWall struct{}

func (w *VWall) Rune() rune {
	return '🟫'
}
