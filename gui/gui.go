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

	gui.drawLeftButtons(left)

	switch gui.page {
	case PageFavorites:
		gui.drawFavorites(right)
	}
}

func (gui *gui) drawConfigure(ui *goi.UI) {
	ui.Label("TODO: Draw Config setup")
}

func (gui *gui) drawFavorites(ui *goi.UI) {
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
		if split[1].Button(fmt.Sprintf("connect_favorit_%d", i), "Connect") {
			fmt.Println("Connect to", f.Name)
		}
		ui.Separator()
	}
}

func (gui *gui) drawLeftButtons(ui *goi.UI) {
	gui.drawLeftButton(ui, PageDirectConnect, "Direct Connect", func() {
		gui.page = PageDirectConnect
	})
	gui.drawLeftButton(ui, PageFavorites, "Favorites", func() {
		gui.page = PageFavorites
	})
}

func (gui *gui) drawLeftButton(ui *goi.UI, page page, label string, action func()) {
	buttonBg := ui.Theme.Surface
	hoverDefault := ui.Theme.Hover
	textFg := ui.Theme.Text

	if gui.page == page {
		ui.Theme.Surface = ui.Theme.Accent
		ui.Theme.Hover = ui.Theme.Accent
		ui.Theme.Text = ui.Theme.Background
	}
	if ui.Button(label, label) {
		action()
	}
	ui.Theme.Surface = buttonBg
	ui.Theme.Text = textFg
	ui.Theme.Hover = hoverDefault
}
