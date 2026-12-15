package gui

import (
	"context"

	"github.com/loissascha/dzgoi/dz"
	"github.com/loissascha/dzli"
	"github.com/loissascha/goi"
)

type page int

const (
	PageDirectConnect page = 0
	PageFavorites     page = 1
)

type mod struct {
	id      uint64
	name    string
	clicked bool
}

type gui struct {
	theme *goi.Theme
	page  page

	dz                      *dz.DZ
	connecting              bool
	connecting_phase        string
	connecting_missing_mods []mod
	connecting_open_func    func(context.Context, uint64) error
	connecting_refresh_func func() dzli.Snapshot

	direct_connect_address          string
	direct_connect_game_port        int
	direct_connect_query_port       int
	direct_connect_add_to_favorites bool
	direct_connect_favorite_name    string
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
