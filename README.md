# Goulder Dash

Goulder Dash is a remake of the famous [Boulder Dash](https://en.wikipedia.org/wiki/Boulder_Dash_(video_game))
game for the Atari 800 from 1984.
Collect all of the treasure while avoiding falling boulders and wandering enemies.
This version is written in Go and renders the game board with [`tcell`](https://github.com/gdamore/tcell).

![](https://github.com/sergev/godash/wiki/images/goulder-dash-demo.gif)

## Gameplay Rules

- `🙂` — player (WASD or arrow keys to move, `P` to wait in place, `X` or `Esc` to quit)
- `💰` — treasure; collect every piece to finish the level
- `🪨` — boulder; falls under gravity and can crush players or enemies
- `💀` — roaming enemy; touching one ends the game
- `░░` — soil; adds a small penalty to your score when you dig through it
- `🟫` — indestructible walls (encoded as `|` and `-` in level files)
- Empty space costs a minimal amount of score with each step

Coins and boulders fall whenever there is empty space beneath them.
Boulders that have gathered momentum by falling can crush anything in their path.

## Requirements

- Go 1.22 or later
- A terminal that supports standard ANSI escape sequences (macOS, Linux, and Windows terminals supported by tcell)

## Build & Run

```bash
go build
./godash levels/level.txt
```

### Scripted Runs

You can replay a recorded set of moves by supplying a file where each non-empty line contains a single character command (`wasdpx`). The `-script` flag drives the simulation and renders each step with a configurable delay:

```bash
./godash -script moves.txt -interval=150ms levels/demo.txt
```

### Level Format

Levels are plain text. The first line contains `HEIGHT WIDTH`.
Each subsequent line represents a row with the symbols described above.
See `levels/demo.txt` for a working example.

## Origin

This port is based on the Scala version originally published at [martez81/ascii-dash](https://github.com/martez81/ascii-dash.git).
