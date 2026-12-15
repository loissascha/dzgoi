package gui

import (
	"fmt"

	"github.com/loissascha/goi"
)

func (gui *gui) drawFavorites(ui *goi.UI) {
	favorites, err := gui.dz.Favorites()
	if err != nil {
		ui.Label(err.Error())
		return
	}

	ui.ScrollArea("favorites_scroll_area", 300, nil, func(u *goi.UI) {
		if len(favorites) == 0 {
			u.Label("No Favorites yet.")
		}

		for i, f := range favorites {
			split := u.Split(goi.Flex(1), goi.Fixed(80), goi.Fixed(80))

			split[0].Label(fmt.Sprintf("%s", f.Name))
			split[1].Label(fmt.Sprintf("%s", *gui.dz.PlayerInfoString(f.Target)))
			if split[2].Button(fmt.Sprintf("select_favorit_%d", i), "Select") {
				gui.selectedFavorite = &f
			}
			u.Separator()
		}
	})

	if gui.selectedFavorite != nil {
		ui.Label(gui.selectedFavorite.Name)
		ui.Label(fmt.Sprintf("Address: %s", gui.selectedFavorite.Address))
		ui.Separator()

		if ui.Button(fmt.Sprintf("connect_favorit"), "Connect") {
			gui.connectToServer(gui.selectedFavorite.Name, gui.selectedFavorite.Target)
		}
		if ui.Button("delete_favorite", "Remove Favorite") {
			gui.dz.Client.RemoveFavorite(gui.selectedFavorite.Address)
			gui.selectedFavorite = nil
			gui.dz.ResetFavorites()
		}
	}
}
