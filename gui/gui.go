package gui

import (
	"fmt"

	"github.com/loissascha/dzgoi/dz"
	"github.com/loissascha/goi"
)

type page int

const (
	PageFavorites page = iota
	PageDirectConnect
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

	buttonBg := ui.Theme.Surface
	hoverDefault := ui.Theme.Hover
	textFg := ui.Theme.Text

	if gui.page == PageFavorites {
		left.Theme.Surface = ui.Theme.Accent
		left.Theme.Hover = ui.Theme.Accent
		left.Theme.Text = ui.Theme.Background
	}
	if left.Button("favorites", "Favorites") {
		gui.page = PageFavorites
	}
	left.Theme.Surface = buttonBg
	left.Theme.Text = textFg
	left.Theme.Hover = hoverDefault

	if gui.page == PageDirectConnect {
		left.Theme.Surface = ui.Theme.Accent
		left.Theme.Hover = ui.Theme.Accent
		left.Theme.Text = ui.Theme.Background
	}
	if left.Button("direct_connect", "Direct Connect") {
		gui.page = PageDirectConnect
	}
	left.Theme.Surface = buttonBg
	left.Theme.Text = textFg
	left.Theme.Hover = hoverDefault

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

	if len(favorites) == 0 {
		ui.Label("No Favorites yet.")
	}

	for i, f := range favorites {
		split := ui.Split(goi.Flex(1), goi.Fixed(100))
		split[0].Label(fmt.Sprintf("%s  |  %s", f.Name, f.Address))
		if split[1].Button(fmt.Sprintf("connect_favorite_%d", i), "Connect") {
			fmt.Println("Connect to", f.Name)
		}
		ui.Separator()
	}
}
