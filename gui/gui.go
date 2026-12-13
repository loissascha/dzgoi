package gui

import (
	"fmt"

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
	count := 0
	ui.Label(fmt.Sprintf("Counter: %d", count))
	if ui.Button("increment", "Add one") {
		count++
	}
}
