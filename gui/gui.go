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
	PageProfile       page = 2
)

type mod struct {
	id      uint64
	name    string
	clicked bool
}

type gui struct {
	theme *goi.Theme
	page  page

	setup *setup

	profileName string

	dz                    *dz.DZ
	connecting            bool
	connectingServerName  string
	connectingPhase       string
	connectingMissingMods []mod
	connectingOpenFunc    func(context.Context, uint64) error
	connectingRefreshFunc func() dzli.Snapshot

	selectedFavorite int

	directConnectAddress        string
	directConnectGamePort       int
	directConnectQueryPort      int
	directConnectAddToFavorites bool
	directConnectFavoriteName   string
}

func NewGUI(theme *goi.Theme, dz *dz.DZ) *gui {
	defaultPage := PageDirectConnect

	profileName := ""
	if dz.Configured {
		favorites, err := dz.Favorites()
		if err != nil {
			panic(err)
		}
		if len(favorites) > 0 {
			defaultPage = PageFavorites
		}
		cfg, err := dz.Client.Config()
		if err != nil {
			panic(err)
		}
		profileName = cfg.Profile
	}

	return &gui{
		theme:       theme,
		page:        defaultPage,
		profileName: profileName,

		dz:               dz,
		selectedFavorite: -1,

		directConnectGamePort:  2302,
		directConnectQueryPort: 2305,
	}
}

func (gui *gui) Run(ui *goi.UI) {
	if !gui.dz.Configured {
		if gui.setup == nil {
			gui.setup = NewSetup(gui.dz)
		}
		gui.setup.draw(ui)
		return
	}

	if gui.connecting {
		gui.drawConnecting(ui)
		return
	}

	ui.Tabs("main_tabs", []string{"Direct Connect", "Favorites", "Profile"}, (*int)(&gui.page))

	switch gui.page {
	case PageDirectConnect:
		gui.drawDirectConnect(ui)
	case PageFavorites:
		gui.drawFavorites(ui)
	case PageProfile:
		gui.drawProfile(ui)
	}
}
