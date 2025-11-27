package main

import (
	"fmt"
	"math/rand"
	"sync"
	"time"

	"github.com/gdamore/tcell/v2"
	"github.com/rivo/tview"
)

const (
	GameWidth  = 40
	GameHeight = 20
	GameSpeed  = 200 * time.Millisecond
)

// Point represents a point on the screen
type Point struct {
	X, Y int
}

// Game holds the state of the game
type Game struct {
	mu        sync.Mutex
	app       *tview.Application
	snake     []Point
	food      Point
	direction Point
	width     int
	height    int
	score     int
	gameOver  bool
	startTime time.Time
	done      chan struct{}
}

// NewGame creates a new game
func NewGame() *Game {
	app := tview.NewApplication()
	game := &Game{
		app:       app,
		snake:     []Point{{X: 10, Y: 5}},
		food:      Point{X: 20, Y: 5},
		direction: Point{X: 1, Y: 0},
		width:     GameWidth,
		height:    GameHeight,
		score:     0,
		gameOver:  false,
		startTime: time.Now(),
		done:      make(chan struct{}),
	}
	return game
}

// Run starts the game loop
func (g *Game) Run() {
	header := tview.NewTextView().
		SetTextAlign(tview.AlignCenter).
		SetText(fmt.Sprintf("Score: %d | Time: 0s", g.score))

	gameView := tview.NewBox().
		SetDrawFunc(func(screen tcell.Screen, x, y, width, height int) (int, int, int, int) {
			g.mu.Lock()
			defer g.mu.Unlock()

			// Draw boundaries
			for i := x; i < x+g.width; i++ {
				screen.SetContent(i, y, tview.BoxDrawingsLightHorizontal, nil, tcell.StyleDefault)
				screen.SetContent(i, y+g.height-1, tview.BoxDrawingsLightHorizontal, nil, tcell.StyleDefault)
			}
			for i := y; i < y+g.height; i++ {
				screen.SetContent(x, i, tview.BoxDrawingsLightVertical, nil, tcell.StyleDefault)
				screen.SetContent(x+g.width-1, i, tview.BoxDrawingsLightVertical, nil, tcell.StyleDefault)
			}
			screen.SetContent(x, y, tview.BoxDrawingsLightDownAndRight, nil, tcell.StyleDefault)
			screen.SetContent(x+g.width-1, y, tview.BoxDrawingsLightDownAndLeft, nil, tcell.StyleDefault)
			screen.SetContent(x, y+g.height-1, tview.BoxDrawingsLightUpAndRight, nil, tcell.StyleDefault)
			screen.SetContent(x+g.width-1, y+g.height-1, tview.BoxDrawingsLightUpAndLeft, nil, tcell.StyleDefault)

			// Draw snake
			for _, p := range g.snake {
				screen.SetContent(x+p.X, y+p.Y, '■', nil, tcell.StyleDefault.Foreground(tcell.ColorGreen))
			}

			// Draw food
			screen.SetContent(x+g.food.X, y+g.food.Y, '●', nil, tcell.StyleDefault.Foreground(tcell.ColorRed))

			if g.gameOver {
				// Draw game over message
				tview.Print(screen, "Game Over", x+g.width/2-5, y+g.height/2, 10, tview.AlignCenter, tcell.ColorRed)
			}

			return x + 1, y + 1, g.width - 2, g.height - 2
		})

	layout := tview.NewFlex().
		SetDirection(tview.FlexRow).
		AddItem(header, 1, 1, false).
		AddItem(gameView, 0, 1, true)

	g.app.SetRoot(layout, true).SetInputCapture(func(event *tcell.EventKey) *tcell.EventKey {
		g.mu.Lock()
		defer g.mu.Unlock()

		if event.Key() == tcell.KeyEscape {
			g.app.Stop()
			return nil
		}
		if g.gameOver {
			return event
		}
		switch event.Key() {
		case tcell.KeyUp:
			if g.direction.Y == 0 {
				g.direction = Point{X: 0, Y: -1}
			}
		case tcell.KeyDown:
			if g.direction.Y == 0 {
				g.direction = Point{X: 0, Y: 1}
			}
		case tcell.KeyLeft:
			if g.direction.X == 0 {
				g.direction = Point{X: -1, Y: 0}
			}
		case tcell.KeyRight:
			if g.direction.X == 0 {
				g.direction = Point{X: 1, Y: 0}
			}
		}
		switch event.Rune() {
		case 'w', 'W':
			if g.direction.Y == 0 {
				g.direction = Point{X: 0, Y: -1}
			}
		case 's', 'S':
			if g.direction.Y == 0 {
				g.direction = Point{X: 0, Y: 1}
			}
		case 'a', 'A':
			if g.direction.X == 0 {
				g.direction = Point{X: -1, Y: 0}
			}
		case 'd', 'D':
			if g.direction.X == 0 {
				g.direction = Point{X: 1, Y: 0}
			}
		}
		return event
	})

	go func() {
		ticker := time.NewTicker(GameSpeed)
		defer ticker.Stop()

		for {
			select {
			case <-ticker.C:
				g.mu.Lock()
				if !g.gameOver {
					g.Update()
					duration := time.Since(g.startTime).Round(time.Second)
					header.SetText(fmt.Sprintf("Score: %d | Time: %s", g.score, duration))
				}
				g.mu.Unlock()
				g.app.QueueUpdateDraw(func() {})
			case <-g.done:
				return
			}
		}
	}()

	if err := g.app.Run(); err != nil {
		panic(err)
	}
	close(g.done)
}

// Update handles the game logic for each frame, assumes lock is held
func (g *Game) Update() {
	head := g.snake[0]
	newHead := Point{X: head.X + g.direction.X, Y: head.Y + g.direction.Y}

	// Check for collision with boundaries
	if newHead.X <= 0 || newHead.X >= g.width-1 || newHead.Y <= 0 || newHead.Y >= g.height-1 {
		g.gameOver = true
		return
	}

	// Check for collision with self
	for _, p := range g.snake {
		if newHead.X == p.X && newHead.Y == p.Y {
			g.gameOver = true
			return
		}
	}

	// Check for collision with food
	if newHead.X == g.food.X && newHead.Y == g.food.Y {
		g.snake = append([]Point{newHead}, g.snake...)
		g.generateFood()
		g.score++
	} else {
		// Move snake
		g.snake = append([]Point{newHead}, g.snake[:len(g.snake)-1]...)
	}
}

func (g *Game) generateFood() {
	for {
		newFood := Point{X: rand.Intn(g.width - 2) + 1, Y: rand.Intn(g.height - 2) + 1}
		onSnake := false
		for _, p := range g.snake {
			if newFood.X == p.X && newFood.Y == p.Y {
				onSnake = true
				break
			}
		}
		if !onSnake {
			g.food = newFood
			return
		}
	}
}

func main() {
	game := NewGame()
	game.Run()
}
