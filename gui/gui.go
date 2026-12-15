package gui

import (
	"fmt"

	"github.com/loissascha/dzgoi/dz"
	"github.com/loissascha/dzli"
	"github.com/loissascha/goi"
)

type page int

const (
	PageDirectConnect page = 0
	PageFavorites     page = 1
)

type gui struct {
	theme *goi.Theme
	page  page

	dz               *dz.DZ
	connecting       bool
	connecting_phase string

	direct_connect_address    string
	direct_connect_game_port  int
	direct_connect_query_port int
}

func NewGUI(theme *goi.Theme, dz *dz.DZ) *gui {
	defaultPage := PageDirectConnect

	if dz.Configured {
		favorites, err := dz.Favorites()
		if err != nil {
			panic(err)
		}
		if len(favorites) > 0 {
			defaultPage = PageFavorites
		}
	}

	return &gui{
		theme: theme,
		page:  defaultPage,

		dz:         dz,
		connecting: false,
	}
}

func (gui *gui) Run(ui *goi.UI) {

	if !gui.dz.Configured {
		gui.drawConfigure(ui)
		return
	}

	if gui.connecting {
		gui.drawConnecting(ui)
		return
	}

	ui.Tabs("main_tabs", []string{"Direct Connect", "Favorites"}, (*int)(&gui.page))

	switch gui.page {
	case PageDirectConnect:
		gui.drawDirectConnect(ui)
	case PageFavorites:
		gui.drawFavorites(ui)
	}
}

func (gui *gui) drawConfigure(ui *goi.UI) {
	ui.Label("TODO: Draw Config setup")
}

func (gui *gui) drawDirectConnect(ui *goi.UI) {
	ui.Label("Address:")
	ui.TextField("address", "", &gui.direct_connect_address)

	ui.Separator()

	split := ui.Split(goi.Flex(1), goi.Flex(1))

	split[0].Label("Game Port:")
	split[0].NumberField("game_port", &gui.direct_connect_game_port, 0, 99999)

	split[1].Label("Query Port:")
	split[1].NumberField("query_port", &gui.direct_connect_query_port, 0, 99999)

	ui.Separator()

	if ui.Button("direct_connect_btn", "Connect") {
		fmt.Println("connect button pressed...")
		target, err := dzli.NewTarget(fmt.Sprintf("%s:%d", gui.direct_connect_address, gui.direct_connect_game_port), gui.direct_connect_query_port)
		if err != nil {
			panic(err)
		}
		gui.connect_to_server(target)
	}
}
