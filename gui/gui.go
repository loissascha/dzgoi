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

	mainSplit[0].Button("left_b", "Left")
	mainSplit[1].Label("Label Right")
}
