package tui3

import (
	"github.com/gdamore/tcell/v3"
)

// the data we need for business logic. This is given to every componenet to modify
// think of this as a global data store
// componenets can have their own internal data such as a cursor
// but if that data needs to cross components it should move here
type Model struct {
	activeBorderStyle tcell.Style
	borderStyle       tcell.Style
	titleStyle        tcell.Style
	contentStyle      tcell.Style
}

// the app, this is mostly internal to the app
type App struct {
	screen     tcell.Screen
	components []Component
	active     Component
	model      Model
}

type Rect struct {
	X0, Y0 int
	X1, Y1 int // exclusive
}

type Component interface {
	Bounds() Rect
	Render(s tcell.Screen, active bool, m *Model)
	OnMouse(ev *tcell.EventMouse, m *Model)
	OnKey(ev *tcell.EventKey, m *Model)
	OnResize(ev *tcell.EventResize, m *Model)
	OnPaste(ev *tcell.EventPaste, m *Model)
}

func (a *App) Add(c Component) {
	a.components = append(a.components, c)
}

func (a *App) HandleKey(ev *tcell.EventKey) {
	if a.active != nil {
		a.active.OnKey(ev, &a.model)
	}
}

func (a *App) Render() {
	for _, c := range a.components {
		if c != a.active {
			c.Render(a.screen, false, &a.model)
		}
	}
	a.active.Render(a.screen, true, &a.model)
}

func (a *App) HandleResize(ev *tcell.EventResize) {
	for _, c := range a.components {
		c.OnResize(ev, &a.model)
	}
}

func (a *App) HandlePaste(ev *tcell.EventPaste) {
	for _, c := range a.components {
		c.OnPaste(ev, &a.model)
	}
}

func (a *App) HandleMouse(ev *tcell.EventMouse) {
	if ev.Buttons() != tcell.Button1 {
		if a.active != nil {
			a.active.OnMouse(ev, &a.model)
		}
		return
	}

	x, y := ev.Position()

	for _, c := range a.components {
		if c.Bounds().Contains(x, y) {
			if a.active != c {
				a.active = c
			}
			a.active.OnMouse(ev, &a.model)
			return
		}
	}
}
