package main

import (
	"bufio"
	"errors"
	"flag"
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/gdamore/tcell/v2"

	"github.com/sergev/godash/game"
)

func main() {
	var scriptPath string
	var interval time.Duration
	flag.StringVar(&scriptPath, "script", "", "path to scripted input file")
	flag.DurationVar(&interval, "interval", 250*time.Millisecond, "delay between scripted moves")
	flag.Parse()

	if flag.NArg() < 1 {
		fmt.Println("usage: godash <level-file> [-script moves.txt]")
		os.Exit(1)
	}

	levelPath := flag.Arg(0)
	g, err := game.NewFromFile(levelPath)
	if err != nil {
		fmt.Fprintf(os.Stderr, "failed to load level: %v\n", err)
		os.Exit(1)
	}

	if scriptPath != "" {
		if err := runScripted(g, scriptPath, interval); err != nil {
			if errors.Is(err, game.ErrExitGame) || errors.Is(err, game.ErrGameOver) {
				return
			}
			fmt.Fprintf(os.Stderr, "script error: %v\n", err)
			os.Exit(1)
		}
		return
	}

	if err := runInteractive(g); err != nil {
		if errors.Is(err, game.ErrExitGame) || errors.Is(err, game.ErrGameOver) {
			return
		}
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		os.Exit(1)
	}
}

func runInteractive(g *game.Game) error {
	screen, err := tcell.NewScreen()
	if err != nil {
		return err
	}
	if err := screen.Init(); err != nil {
		return err
	}
	defer screen.Fini()

	screen.Clear()
	baseStyle := tcell.StyleDefault.Background(tcell.ColorBlack).Foreground(tcell.ColorWhite)
	status := "Use WASD or arrow keys to move. P waits, X exits."
	gameOver := false
	playerDead := false

	draw := func() {
		screen.Clear()
		writeString(screen, 0, 0, baseStyle.Bold(true), fmt.Sprintf("Score: %d  Treasure left: %d", g.Score(), g.Treasure()))
		writeString(screen, 1, 0, baseStyle, status)

		board := g.BoardSnapshot()
		offsetY := 3
		for row := 0; row < g.Height(); row++ {
			for col := 0; col < g.Width(); col++ {
				thing := board[row*g.Width()+col]
				style := styleForThing(baseStyle, thing)
				cellX := col * 2
				r := thing.Rune()
				screen.SetContent(cellX, row+offsetY, r, nil, style)
				fill := ' '
				if _, ok := thing.(*game.Turf); ok {
					fill = r
				}
				screen.SetContent(cellX+1, row+offsetY, fill, nil, style)
			}
		}
		screen.Show()
	}

	draw()

	for {
		ev := screen.PollEvent()
		switch evt := ev.(type) {
		case *tcell.EventResize:
			screen.Sync()
			draw()
		case *tcell.EventKey:
			switch evt.Key() {
			case tcell.KeyEscape, tcell.KeyCtrlC:
				return nil
			case tcell.KeyRune:
				r := evt.Rune()
				if r == 'x' || r == 'X' {
					return nil
				}
				if gameOver || playerDead {
					continue
				}
				if err := processCommand(g, r); err != nil {
					var msg string
					switch {
					case errors.Is(err, game.ErrGameOver):
						gameOver = true
						msg = "You collected all treasure! Press ESC to exit."
					case errors.Is(err, game.ErrPlayerDead):
						playerDead = true
						msg = "You were crushed or caught. Press ESC to exit."
					case errors.Is(err, game.ErrIllegalMove):
						msg = "Illegal move."
					default:
						msg = err.Error()
					}
					status = msg
				} else {
					status = "Use WASD or arrow keys to move. P waits, X exits."
				}
				draw()
			default:
				if gameOver || playerDead {
					continue
				}
				var dir game.Direction
				ok := true
				switch evt.Key() {
				case tcell.KeyUp:
					dir = game.Up
				case tcell.KeyDown:
					dir = game.Down
				case tcell.KeyLeft:
					dir = game.Left
				case tcell.KeyRight:
					dir = game.Right
				default:
					ok = false
				}
				if !ok {
					continue
				}
				if err := executeMove(g, dir); err != nil {
					var msg string
					switch {
					case errors.Is(err, game.ErrGameOver):
						gameOver = true
						msg = "You collected all treasure! Press ESC to exit."
					case errors.Is(err, game.ErrPlayerDead):
						playerDead = true
						msg = "You were crushed or caught. Press ESC to exit."
					case errors.Is(err, game.ErrIllegalMove):
						msg = "Illegal move."
					default:
						msg = err.Error()
					}
					status = msg
				} else {
					status = "Use WASD or arrow keys to move. P waits, X exits."
				}
				draw()
			}
		}
	}
}

func runScripted(g *game.Game, path string, interval time.Duration) error {
	commands, err := readScript(path)
	if err != nil {
		return err
	}

	screen, err := tcell.NewScreen()
	if err != nil {
		return err
	}
	if err := screen.Init(); err != nil {
		return err
	}
	defer screen.Fini()

	baseStyle := tcell.StyleDefault.Background(tcell.ColorBlack).Foreground(tcell.ColorWhite)
	status := "Running scripted input..."

	draw := func() {
		screen.Clear()
		writeString(screen, 0, 0, baseStyle.Bold(true), fmt.Sprintf("Score: %d  Treasure left: %d", g.Score(), g.Treasure()))
		writeString(screen, 1, 0, baseStyle, status)
		board := g.BoardSnapshot()
		offsetY := 3
		for row := 0; row < g.Height(); row++ {
			for col := 0; col < g.Width(); col++ {
				thing := board[row*g.Width()+col]
				style := styleForThing(baseStyle, thing)
				cellX := col * 2
				r := thing.Rune()
				screen.SetContent(cellX, row+offsetY, r, nil, style)
				fill := ' '
				if _, ok := thing.(*game.Turf); ok {
					fill = r
				}
				screen.SetContent(cellX+1, row+offsetY, fill, nil, style)
			}
		}
		screen.Show()
	}

	draw()

	for _, cmd := range commands {
		if cmd == 'x' || cmd == 'X' {
			status = "Script requested exit."
			draw()
			return game.ErrExitGame
		}
		if err := processCommand(g, cmd); err != nil {
			switch {
			case errors.Is(err, game.ErrGameOver):
				status = "Script completed the level! Press any key to exit."
				draw()
				screen.PollEvent()
				return game.ErrGameOver
			case errors.Is(err, game.ErrPlayerDead):
				status = "Script caused player death. Press any key to exit."
				draw()
				screen.PollEvent()
				return game.ErrPlayerDead
			case errors.Is(err, game.ErrIllegalMove):
				status = "Script attempted illegal move. Press any key to exit."
			default:
				status = fmt.Sprintf("Script error: %v", err)
			}
			draw()
			screen.PollEvent()
			return err
		}
		draw()
		time.Sleep(interval)
	}

	status = "Script finished. Press any key to exit."
	draw()
	screen.PollEvent()
	return nil
}

func processCommand(g *game.Game, r rune) error {
	switch {
	case r == 'w' || r == 'W':
		return executeMove(g, game.Up)
	case r == 's' || r == 'S':
		return executeMove(g, game.Down)
	case r == 'a' || r == 'A':
		return executeMove(g, game.Left)
	case r == 'd' || r == 'D':
		return executeMove(g, game.Right)
	case r == 'p' || r == 'P':
		return executeMove(g, game.Stay)
	default:
		return nil
	}
}

func executeMove(g *game.Game, dir game.Direction) error {
	if err := g.QueuePlayerMove(dir); err != nil {
		return err
	}
	err := g.Frame()
	if err != nil {
		return err
	}
	if !g.Alive() {
		return game.ErrPlayerDead
	}
	return nil
}

func readScript(path string) ([]rune, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	var moves []rune
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" {
			continue
		}
		r := []rune(line)
		moves = append(moves, r[0])
	}
	if err := scanner.Err(); err != nil {
		return nil, err
	}
	return moves, nil
}

func writeString(screen tcell.Screen, x, y int, style tcell.Style, text string) {
	for i, r := range text {
		screen.SetContent(x+i, y, r, nil, style)
	}
}

func styleForThing(base tcell.Style, t game.Thing) tcell.Style {
	switch t.(type) {
	case *game.Player:
		return base.Foreground(tcell.ColorGreen).Bold(true)
	case *game.PsychoKiller:
		return base.Foreground(tcell.ColorRed)
	case *game.Diamond:
		return base.Foreground(tcell.ColorYellow)
	case *game.Boulder:
		return base.Foreground(tcell.ColorGrey)
	case *game.Turf:
		return base.Foreground(tcell.ColorSaddleBrown)
	case *game.HWall, *game.VWall:
		return base.Foreground(tcell.ColorBlue)
	default:
		return base
	}
}
