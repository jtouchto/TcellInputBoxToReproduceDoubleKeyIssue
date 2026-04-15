package tui3

import (
	"strings"

	"github.com/gdamore/tcell/v3"
	"github.com/gdamore/tcell/v3/color"
)

type chatCursor struct {
	x int
	y int
}

type chatInput struct {
	rect        Rect
	inputString []string
	height      int
	cursor      chatCursor
	inPasteMode bool
	pasteBuffer strings.Builder
}

func newChatInput(s tcell.Screen) *chatInput {
	w, h := s.Size()
	height := 6
	input := chatInput{
		height: height,
		rect: Rect{
			X0: 0,
			X1: w - 1,
			Y0: h - height,
			Y1: h - 1,
		},
		inputString: []string{"test"},
		cursor:      chatCursor{3, 0},
	}
	return &input
}

func (c *chatInput) OnResize(ev *tcell.EventResize, m *Model) {
	w, h := ev.Size()
	c.rect = Rect{
		X0: 0,
		X1: w - 1,
		Y0: h - c.height,
		Y1: h - 1,
	}
}

func (c chatInput) Bounds() Rect {
	return c.rect
}

func (c *chatInput) Render(s tcell.Screen, active bool, m *Model) {
	drawBox(s, *m, active, c.rect.X0, c.rect.X1, c.rect.Y0, c.rect.Y1, strings.Join(c.inputString, "\n"), "Input")

	// draw cursor (highlight cell)
	cursorX := c.rect.X0 + 1 + c.cursor.x
	cursorY := c.rect.Y0 + 1 + c.cursor.y

	cursorStyle := tcell.StyleDefault.Background(color.DimGray).Blink(true)

	if cursorX < c.rect.X1 {

		var ch rune = ' '

		//get the rune at the cursor position
		if c.cursor.x < len(c.inputString[c.cursor.y]) {
			ch = rune(c.inputString[c.cursor.y][c.cursor.x])
		}

		//redisplay it using the cursor style
		s.SetContent(cursorX, cursorY, ch, nil, cursorStyle)
	}
}

func (c *chatInput) OnMouse(ev *tcell.EventMouse, m *Model) {

}

func (c *chatInput) OnPaste(ev *tcell.EventPaste, m *Model) {
	if ev.Start() {
		c.inPasteMode = true
		c.pasteBuffer.Reset()
	} else if ev.End() {
		c.inPasteMode = false
		text := c.pasteBuffer.String()

		//default case plain text input
		if text != "" {

			currentString := c.inputString[c.cursor.y]
			frontHalf := currentString[:c.cursor.x]
			var backHalf string = ""
			if c.cursor.x < len(currentString) {
				backHalf = currentString[c.cursor.x:]
			}

			//splice
			// if c.cursor.x > 0 {
			currentString = frontHalf + text + backHalf

			// } else if c.cursor.x == 0 {
			// 	currentString = s + backHalf
			// }
			c.inputString[c.cursor.y] = currentString
			c.cursor.x += len(text)
		}

	}
}

func (c *chatInput) OnKey(ev *tcell.EventKey, m *Model) {

	switch ev.Key() {
	case tcell.KeyEnter:

		//split the string at cursor.y at cursor.x
		//and insert a new string at cursor.y + 1 with its contents
		currentString := c.inputString[c.cursor.y]
		frontHalf := currentString[:c.cursor.x]
		var backHalf string = " "
		if c.cursor.x < len(currentString) {
			backHalf = currentString[c.cursor.x:]
		}

		//our current string is now only the characters up to c.cursor.x where we split
		c.inputString[c.cursor.y] = frontHalf

		//our new slice of strings is our old slice including the slice at c.cursor.y
		newInputString := c.inputString[:c.cursor.y+1]
		//add the back half of our sliced string
		newInputString = append(newInputString, backHalf)

		//If there is more input add it
		if c.cursor.y < len(c.inputString) {
			newInputString = append(newInputString, c.inputString[c.cursor.y+1:]...)
		}
		c.inputString = newInputString
		c.cursor.x = 0
		c.cursor.y++

		return

	case tcell.KeyBackspace, tcell.KeyBackspace2:
		currentString := c.inputString[c.cursor.y]

		if c.cursor.x > 0 {
			currentString =
				currentString[:c.cursor.x-1] +
					currentString[c.cursor.x:]
			c.inputString[c.cursor.y] = currentString
			c.cursor.x--
		}
		return

	case tcell.KeyLeft:
		if c.cursor.x > 0 {
			c.cursor.x--
		}
		return

	case tcell.KeyRight:
		if c.cursor.x < len(c.inputString[c.cursor.y]) {
			c.cursor.x++
		}
		return

	case tcell.KeyUp:
		if c.cursor.y > 0 {
			c.cursor.y--
			c.cursor.x = min(c.cursor.x, len(c.inputString[c.cursor.y])-1)
		}
		return

	case tcell.KeyDown:
		if c.cursor.y < len(c.inputString)-1 {
			c.cursor.y++
			c.cursor.x = min(c.cursor.x, len(c.inputString[c.cursor.y])-1)
		}
		return
	}

	//default case plain text input
	if s := ev.Str(); s != "" {

		currentString := c.inputString[c.cursor.y]
		frontHalf := currentString[:c.cursor.x]
		var backHalf string = ""
		if c.cursor.x < len(currentString) {
			backHalf = currentString[c.cursor.x:]
		}

		//splice
		// if c.cursor.x > 0 {
		currentString = frontHalf + s + backHalf

		// } else if c.cursor.x == 0 {
		// 	currentString = s + backHalf
		// }
		c.inputString[c.cursor.y] = currentString
		c.cursor.x += len(s)
	}
}
