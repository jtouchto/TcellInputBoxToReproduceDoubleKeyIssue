package tui3

import (
	"log"
	"os"
	"time"

	"github.com/gdamore/tcell/v3"
	"github.com/gdamore/tcell/v3/color"
)

func (r Rect) Contains(x, y int) bool {
	return x >= r.X0 && x < r.X1 && y >= r.Y0 && y < r.Y1
}

func initTcell(tcell.Style) tcell.Screen {
	s, err := tcell.NewScreen()
	if err != nil {
		log.Fatalf("%+v", err)
	}
	if err := s.Init(); err != nil {
		log.Fatalf("%+v", err)
	}

	defStyle := tcell.StyleDefault.Background(color.Reset).Foreground(color.Reset)
	s.SetStyle(defStyle)

	s.EnableMouse()
	s.EnablePaste()
	s.Clear()
	return s
}

func TestTcell() {
	//setup logging
	file, err := os.OpenFile("app.log", os.O_CREATE|os.O_TRUNC|os.O_WRONLY, 0644)
	if err != nil {
		log.Fatal(err)
	}
	defer file.Close()

	log.SetOutput(file)
	log.SetFlags(log.Ldate | log.Ltime | log.Lshortfile)
	//end setup logging

	defStyle := tcell.StyleDefault.Background(color.Reset).Foreground(color.Reset)

	// Initialize screen
	s := initTcell(defStyle)

	app := App{
		screen: s,
		model: Model{
			activeBorderStyle: tcell.StyleDefault.Background(color.Reset).Foreground(color.Green),
			borderStyle:       tcell.StyleDefault.Background(color.Reset).Foreground(color.Gray),
			titleStyle:        tcell.StyleDefault.Background(color.Reset).Foreground(color.Yellow),
			contentStyle:      tcell.StyleDefault.Background(color.Reset).Foreground(color.Reset),
		},
	}

	chatInput := newChatInput(s)
	app.Add(chatInput)
	app.active = chatInput

	quit := func() {
		// You have to catch panics in a defer, clean up, and
		// re-raise them - otherwise your application can
		// die without leaving any diagnostic trace.
		maybePanic := recover()
		s.Fini()
		if maybePanic != nil {
			panic(maybePanic)
		}
	}
	defer quit()

	startTime := time.Now()
	initalRender := true
	// Event loop
	for {
		// Update screen
		app.Render()
		s.Show()

		ev := <-s.EventQ()

		//on startup ignore inital events (prevents a lot of garbage input)
		if initalRender {
			if time.Since(startTime) > time.Millisecond*500 {
				initalRender = false
			}
			continue
		}

		// Process event
		switch ev := ev.(type) {
		case *tcell.EventResize:
			app.HandleResize(ev)
			s.Sync()
		case *tcell.EventPaste:
			app.HandlePaste(ev)
			s.Sync()
		case *tcell.EventKey:
			if ev.Key() == tcell.KeyEscape || ev.Key() == tcell.KeyCtrlC {
				return
			}
			app.HandleKey(ev)
		case *tcell.EventMouse:
			app.HandleMouse(ev)
		}
	}
}
