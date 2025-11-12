package game_test

import (
	"errors"
	"math/rand"
	"strings"
	"testing"

	"github.com/sergev/godash/game"
)

func newGame(t *testing.T, layout string) *game.Game {
	t.Helper()
	g, err := game.NewFromReader(strings.NewReader(layout))
	if err != nil {
		t.Fatalf("NewFromReader failed: %v", err)
	}
	g.Rng = rand.New(rand.NewSource(42))
	return g
}

func TestLevelParsing(t *testing.T) {
	const layout = `3 4
*+

----`

	g := newGame(t, layout)
	if g.Height() != 3 || g.Width() != 4 {
		t.Fatalf("expected board 3x4, got %dx%d", g.Height(), g.Width())
	}
	if g.Treasure() != 1 {
		t.Fatalf("expected 1 treasure, got %d", g.Treasure())
	}
	if !g.Alive() {
		t.Fatal("player should be alive")
	}
}

func TestCollectDiamondEndsGame(t *testing.T) {
	const layout = `3 3
*+

---`

	g := newGame(t, layout)
	if err := g.QueuePlayerMove(game.Right); err != nil {
		t.Fatalf("QueuePlayerMove: %v", err)
	}
	err := g.Frame()
	if !errors.Is(err, game.ErrGameOver) {
		t.Fatalf("expected ErrGameOver, got %v", err)
	}
	if score := g.Score(); score != 30 {
		t.Fatalf("expected score 30, got %d", score)
	}
	if g.Treasure() != 0 {
		t.Fatalf("expected treasure 0, got %d", g.Treasure())
	}
}

func TestBoulderCrushesPlayer(t *testing.T) {
	const layout = `4 3
 O

 *
---`

	g := newGame(t, layout)
	for i := 0; i < 2; i++ {
		if err := g.Frame(); err != nil && !errors.Is(err, game.ErrGameOver) {
			t.Fatalf("Frame step %d: %v", i, err)
		}
	}
	if g.Alive() {
		t.Fatal("player should have been crushed by boulder")
	}
	if err := g.QueuePlayerMove(game.Left); !errors.Is(err, game.ErrPlayerDead) {
		t.Fatalf("expected ErrPlayerDead when queuing move, got %v", err)
	}
}

func TestStayCommandAllowsGravity(t *testing.T) {
	const layout = `4 3
 +

 *
---`

	g := newGame(t, layout)
	if err := g.QueuePlayerMove(game.Stay); err != nil {
		t.Fatalf("queue stay: %v", err)
	}
	if err := g.Frame(); err != nil {
		t.Fatalf("frame: %v", err)
	}
	board := g.BoardSnapshot()
	diamondCount := 0
	for idx, thing := range board {
		if _, ok := thing.(*game.Diamond); ok {
			diamondCount++
			if idx != 4 {
				t.Fatalf("expected diamond at index 4 after fall, got %d", idx)
			}
		}
	}
	if diamondCount != 1 {
		t.Fatalf("expected exactly one diamond, got %d", diamondCount)
	}
}

func TestBoulderRollsRight(t *testing.T) {
	const layout = `4 4
*   
 O  
 O  
----`

	g := newGame(t, layout)
	for i := 0; i < 2; i++ {
		if err := g.Frame(); err != nil && !errors.Is(err, game.ErrGameOver) {
			t.Fatalf("Frame step %d: %v", i, err)
		}
	}
	board := g.BoardSnapshot()
	if _, ok := board[5].(*game.Space); !ok {
		t.Fatalf("expected original top boulder position to become space, got %T", board[5])
	}
	if _, ok := board[9].(*game.Boulder); !ok {
		t.Fatalf("expected base boulder to remain in place, got %T", board[9])
	}
	if _, ok := board[10].(*game.Boulder); !ok {
		t.Fatalf("expected boulder to roll down-right to index 10, got %T", board[10])
	}
}

func TestBoulderRollsLeft(t *testing.T) {
	const layout = `4 4
*  -
  O-
  O-
----`

	g := newGame(t, layout)
	for i := 0; i < 2; i++ {
		if err := g.Frame(); err != nil && !errors.Is(err, game.ErrGameOver) {
			t.Fatalf("Frame step %d: %v", i, err)
		}
	}
	board := g.BoardSnapshot()
	if _, ok := board[6].(*game.Space); !ok {
		t.Fatalf("expected original top boulder position to become space, got %T", board[6])
	}
	if _, ok := board[10].(*game.Boulder); !ok {
		t.Fatalf("expected base boulder to remain in place, got %T", board[10])
	}
	if _, ok := board[9].(*game.Boulder); !ok {
		t.Fatalf("expected boulder to roll down-left to index 9, got %T", board[9])
	}
}

func TestADLevelParsing(t *testing.T) {
	const layout = `AD
size=3x2
diamonds=1
WWW
Prd
`

	g := newGame(t, layout)
	if g.Height() != 2 || g.Width() != 3 {
		t.Fatalf("expected board 2x3, got %dx%d", g.Height(), g.Width())
	}
	if g.Treasure() != 1 {
		t.Fatalf("expected 1 treasure, got %d", g.Treasure())
	}
	if !g.Alive() {
		t.Fatal("player should be alive")
	}
}

func TestPlayerPushesBoulderHorizontally(t *testing.T) {
	const layout = "2 4\n*O  \n    \n"

	g := newGame(t, layout)
	if err := g.QueuePlayerMove(game.Right); err != nil {
		t.Fatalf("QueuePlayerMove: %v", err)
	}
	if err := g.Frame(); err != nil && !errors.Is(err, game.ErrGameOver) {
		t.Fatalf("Frame: %v", err)
	}
	board := g.BoardSnapshot()
	if _, ok := board[0].(*game.Space); !ok {
		t.Fatalf("expected original player position to become space, got %T", board[0])
	}
	if _, ok := board[1].(*game.Player); !ok {
		t.Fatalf("expected player to occupy former boulder position, got %T", board[1])
	}
	if _, ok := board[2].(*game.Boulder); !ok {
		t.Fatalf("expected boulder to move right, got %T", board[2])
	}
}
