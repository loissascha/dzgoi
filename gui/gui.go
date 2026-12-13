package gui

import (
	"github.com/loissascha/goi"
)

type page int

const (
	PageFavorites page = iota
)

type gui struct {
	theme *goi.Theme
	page  page
}

func NewGUI(theme *goi.Theme) *gui {
	return &gui{
		theme: theme,
		page:  PageFavorites,
	}
}

func (gui *gui) Run(ui *goi.UI) {

	mainSplit := ui.Split(goi.Fixed(150), goi.Flex(1))
	left := mainSplit[0]
	right := mainSplit[1]

	if left.Button("favorites", "Favorites") {
		gui.page = PageFavorites
	}
	// left.Progress(1.0)

	gui.drawFavorites(right)
}

func (gui *gui) drawFavorites(ui *goi.UI) {
	previous := ui.Theme.Text
	ui.Theme.Text = ui.Theme.Accent
	ui.Label("Favorites")
	ui.Theme.Text = previous
}
