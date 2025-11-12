package game

import "errors"

var (
	ErrGameOver    = errors.New("game over")
	ErrIllegalMove = errors.New("illegal move")
	ErrExitGame    = errors.New("exit game")
	ErrPlayerDead  = errors.New("player died")
)
