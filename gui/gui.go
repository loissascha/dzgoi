package gui

import (
	"github.com/loissascha/goi"
)

type gui struct {
	theme *goi.Theme
}

func NewGUI(theme *goi.Theme) *gui {
	return &gui{
		theme: theme,
	}
}

func (gui *gui) Run(ui *goi.UI) {

	mainSplit := ui.Split(goi.Fixed(150), goi.Flex(1))
	left := mainSplit[0]
	right := mainSplit[1]

	left.Button("left_b", "Left")
	right.Label("Label Right")
}
