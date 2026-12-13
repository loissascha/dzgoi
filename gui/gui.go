package gui

import (
	"fmt"

	"github.com/loissascha/dzgoi/dz"
	"github.com/loissascha/goi"
)

type page int

const (
	PageFavorites page = iota
)

type gui struct {
	theme *goi.Theme
	page  page
	dz    *dz.DZ
}

func NewGUI(theme *goi.Theme, dz *dz.DZ) *gui {
	return &gui{
		theme: theme,
		page:  PageFavorites,
		dz:    dz,
	}
}

func (gui *gui) Run(ui *goi.UI) {

	if !gui.dz.Configured {
		gui.drawConfigure(ui)
		return
	}

	mainSplit := ui.Split(goi.Fixed(150), goi.Flex(1))
	left := mainSplit[0]
	right := mainSplit[1]

	if left.Button("favorites", "Favorites") {
		gui.page = PageFavorites
	}
	// left.Progress(1.0)

	gui.drawFavorites(right)
}

func (gui *gui) drawConfigure(ui *goi.UI) {
	ui.Label("TODO: Draw Config setup")
}

func (gui *gui) drawFavorites(ui *goi.UI) {
	// previous := ui.Theme.Text
	// ui.Theme.Text = ui.Theme.Accent
	// ui.Label("Favorites")
	// ui.Theme.Text = previous

	favorites, err := gui.dz.Favorites()
	if err != nil {
		ui.Label(err.Error())
		return
	}

	for _, f := range favorites {
		ui.Label(fmt.Sprintf("%s  |  %s", f.Name, f.Address))
	}
}
