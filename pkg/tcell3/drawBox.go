package tui3

import (
	"github.com/gdamore/tcell/v3"
)

func drawBox(
	s tcell.Screen,
	m Model,
	active bool,
	x1, x2, y1, y2 int,
	text string,
	title string,
) {
	contentStyle := m.contentStyle
	titleStyle := m.titleStyle
	var borderStyle tcell.Style
	if active == true {
		borderStyle = m.activeBorderStyle
	} else {
		borderStyle = m.borderStyle
	}

	if y2 < y1 {
		y1, y2 = y2, y1
	}
	if x2 < x1 {
		x1, x2 = x2, x1
	}

	width := x2 - x1 + 1
	height := y2 - y1 + 1

	// Must have space for borders + at least 1 content row
	if width < 3 || height < 3 {
		return
	}

	// Fill background
	for row := y1 + 1; row < y2; row++ {
		for col := x1 + 1; col < x2; col++ {
			s.SetContent(col, row, ' ', nil, contentStyle)
		}
	}

	// Draw borders
	for col := x1; col <= x2; col++ {
		s.SetContent(col, y1, tcell.RuneHLine, nil, borderStyle)
		s.SetContent(col, y2, tcell.RuneHLine, nil, borderStyle)
	}
	for row := y1 + 1; row < y2; row++ {
		s.SetContent(x1, row, tcell.RuneVLine, nil, borderStyle)
		s.SetContent(x2, row, tcell.RuneVLine, nil, borderStyle)
	}

	// Corners
	s.SetContent(x1, y1, tcell.RuneULCorner, nil, borderStyle)
	s.SetContent(x2, y1, tcell.RuneURCorner, nil, borderStyle)
	s.SetContent(x1, y2, tcell.RuneLLCorner, nil, borderStyle)
	s.SetContent(x2, y2, tcell.RuneLRCorner, nil, borderStyle)

	// ✅ Draw title IF it fits
	if title != "" && width > len(title)+4 {
		titleX := x1 + 2
		y := y1

		for i, r := range title {
			if titleX+i >= x2 {
				break
			}
			s.SetContent(titleX+i, y, r, nil, titleStyle)
		}
	}

	// ✅ Draw content
	drawText(
		s,
		x1+1,
		y1+1,
		x2-1,
		y2-1,
		contentStyle,
		text,
	)
}
