package game

import (
	"bufio"
	"fmt"
	"io"
	"math/rand"
	"os"
	"strconv"
	"strings"
	"time"
)

type Game struct {
	width     int
	height    int
	board     []Thing
	playerPos int
	treasure  int
	Rng       *rand.Rand
}

func NewFromReader(r io.Reader) (*Game, error) {
	scanner := bufio.NewScanner(r)
	if !scanner.Scan() {
		return nil, fmt.Errorf("level file missing dimension line")
	}
	firstLine := scanner.Text()
	if strings.TrimSpace(firstLine) == "AD" {
		return newGameFromAD(scanner)
	}

	fields := strings.Fields(firstLine)
	if len(fields) < 2 {
		return nil, fmt.Errorf("invalid level dimension line")
	}
	height, err := strconv.Atoi(fields[0])
	if err != nil {
		return nil, fmt.Errorf("invalid height: %w", err)
	}
	width, err := strconv.Atoi(fields[1])
	if err != nil {
		return nil, fmt.Errorf("invalid width: %w", err)
	}

	var builder strings.Builder
	lineCount := 0
	for scanner.Scan() {
		line := scanner.Text()
		// Allow shorter lines by padding spaces.
		if len(line) < width {
			line = line + strings.Repeat(" ", width-len(line))
		}
		builder.WriteString(line)
		lineCount++
	}
	if err := scanner.Err(); err != nil {
		return nil, err
	}
	if lineCount != height {
		return nil, fmt.Errorf("expected %d rows, found %d", height, lineCount)
	}

	return newGameWithBoard(width, height, builder.String())
}

func NewFromFile(path string) (*Game, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer file.Close()
	return NewFromReader(file)
}

func newGameWithBoard(width, height int, boardString string) (*Game, error) {
	g := &Game{
		width:     width,
		height:    height,
		board:     make([]Thing, width*height),
		playerPos: -1,
		Rng:       rand.New(rand.NewSource(time.Now().UnixNano())),
	}
	if err := g.init(boardString); err != nil {
		return nil, err
	}
	return g, nil
}

func newGameFromAD(scanner *bufio.Scanner) (*Game, error) {
	var width, height int
	var rows []string
	boardStarted := false

	for scanner.Scan() {
		line := scanner.Text()
		trimmed := strings.TrimSpace(line)

		if width == 0 || height == 0 {
			if strings.HasPrefix(trimmed, "size=") {
				sizeSpec := strings.TrimPrefix(trimmed, "size=")
				parts := strings.Split(sizeSpec, "x")
				if len(parts) != 2 {
					return nil, fmt.Errorf("invalid size specification: %q", trimmed)
				}
				w, err := strconv.Atoi(parts[0])
				if err != nil {
					return nil, fmt.Errorf("invalid width: %w", err)
				}
				h, err := strconv.Atoi(parts[1])
				if err != nil {
					return nil, fmt.Errorf("invalid height: %w", err)
				}
				width = w
				height = h
			}
			continue
		}

		if !boardStarted {
			if trimmed == "" {
				continue
			}
			translated, err := translateADLine(line, width)
			if err != nil {
				continue
			}
			boardStarted = true
			rows = append(rows, translated)
			if len(rows) == height {
				break
			}
			continue
		}

		translated, err := translateADLine(line, width)
		if err != nil {
			return nil, fmt.Errorf("invalid board line: %w", err)
		}
		rows = append(rows, translated)
		if len(rows) == height {
			break
		}
	}

	if err := scanner.Err(); err != nil {
		return nil, err
	}
	if width == 0 || height == 0 {
		return nil, fmt.Errorf("AD level missing size metadata")
	}
	if len(rows) != height {
		return nil, fmt.Errorf("expected %d AD level rows, found %d", height, len(rows))
	}

	var builder strings.Builder
	for _, row := range rows {
		builder.WriteString(row)
	}
	return newGameWithBoard(width, height, builder.String())
}

func translateADLine(line string, width int) (string, error) {
	runes := []rune(line)
	for len(runes) < width {
		runes = append(runes, ' ')
	}
	if len(runes) > width {
		runes = runes[:width]
	}

	var builder strings.Builder
	builder.Grow(width)
	for _, r := range runes {
		mapped, ok := mapADRune(r)
		if !ok {
			return "", fmt.Errorf("unrecognized character %q", r)
		}
		builder.WriteRune(mapped)
	}
	return builder.String(), nil
}

func mapADRune(r rune) (rune, bool) {
	switch r {
	case ' ':
		return ' ', true
	case '.', 'B', 'C', 'Q':
		return '#', true
	case 'a':
		return 'x', true
	case 'd':
		return '+', true
	case 'P':
		return '*', true
	case 'r':
		return 'O', true
	case 'w', 'M', 'W':
		return '-', true
	case 'H':
		return ' ', true
	default:
		return 0, false
	}
}
func (g *Game) init(boardString string) error {
	for idx, char := range boardString {
		thing, err := g.makeThing(idx, char)
		if err != nil {
			return fmt.Errorf("at index %d: %w", idx, err)
		}
		g.board[idx] = thing
	}
	if g.playerPos == -1 {
		return fmt.Errorf("player not found in level")
	}
	return nil
}

func (g *Game) makeThing(idx int, char rune) (Thing, error) {
	switch char {
	case '#':
		return NewTurf(), nil
	case ' ':
		return NewSpace(), nil
	case '+':
		g.treasure++
		return NewDiamond(), nil
	case 'O':
		return &Boulder{}, nil
	case '*':
		g.playerPos = idx
		return NewPlayer(), nil
	case '-':
		return &HWall{}, nil
	case '|':
		return &VWall{}, nil
	case 'x':
		return &PsychoKiller{}, nil
	default:
		return nil, fmt.Errorf("illegal character: %q", char)
	}
}

func (g *Game) size() int {
	return len(g.board)
}

func (g *Game) Width() int {
	return g.width
}

func (g *Game) Height() int {
	return g.height
}

func (g *Game) BoardSnapshot() []Thing {
	out := make([]Thing, len(g.board))
	copy(out, g.board)
	return out
}

func (g *Game) Player() (*Player, error) {
	player, ok := g.board[g.playerPos].(*Player)
	if !ok {
		return nil, ErrPlayerDead
	}
	return player, nil
}

func (g *Game) moveIndex(position int, direction Direction) (int, bool) {
	row := position / g.width
	col := position % g.width
	switch direction {
	case Left:
		if col == 0 {
			return position, false
		}
	case Right:
		if col == g.width-1 {
			return position, false
		}
	case Up:
		if row == 0 {
			return position, false
		}
	case Down:
		if row == g.height-1 {
			return position, false
		}
	}
	return position + direction.Delta(g.width), true
}

func (g *Game) Frame() error {
	visited := make(map[Thing]struct{})
	for idx := 0; idx < len(g.board); idx++ {
		thing := g.board[idx]
		if _, ok := visited[thing]; ok {
			continue
		}
		visited[thing] = struct{}{}
		movable, ok := thing.(Movable)
		if !ok {
			continue
		}

		dir := movable.NextMove(g, idx)
		if dir == Stay {
			continue
		}
		target, ok := g.moveIndex(idx, dir)
		if !ok || target < 0 || target >= len(g.board) {
			continue
		}

		if player, ok := movable.(*Player); ok {
			if dir == Left || dir == Right {
				if boulder, ok := g.board[target].(*Boulder); ok {
					if pushTarget, pushOK := g.moveIndex(target, dir); pushOK {
						if _, space := g.board[pushTarget].(*Space); space {
							g.board[pushTarget] = boulder
							g.board[idx] = NewSpace()
							g.board[target] = movable
							g.playerPos = target
							player.movesConsumed++
							visited[boulder] = struct{}{}
							continue
						}
					}
				}
			}
		}
		consumed, err := movable.Consume(g.board[target])
		if err != nil {
			continue
		}
		if _, isDiamond := g.board[target].(*Diamond); isDiamond {
			g.treasure--
		}
		if player, ok := movable.(*Player); ok {
			g.playerPos = target
			player.movesConsumed++
		}
		g.board[idx] = consumed
		g.board[target] = thing
	}
	if g.treasure == 0 {
		return ErrGameOver
	}
	return nil
}

func (g *Game) RenderString() string {
	var sb strings.Builder
	for i, thing := range g.board {
		sb.WriteRune(thing.Rune())
		if (i+1)%g.width == 0 {
			sb.WriteRune('\n')
		}
	}
	return sb.String()
}

func (g *Game) Treasure() int {
	return g.treasure
}

func (g *Game) QueuePlayerMove(dir Direction) error {
	player, err := g.Player()
	if err != nil {
		return err
	}
	player.QueueMove(dir)
	return nil
}

func (g *Game) Score() int {
	player, err := g.Player()
	if err != nil {
		return 0
	}
	return player.Score()
}

func (g *Game) Alive() bool {
	_, err := g.Player()
	return err == nil
}
