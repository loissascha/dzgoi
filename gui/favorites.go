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

	rows := [][]string{}
	for _, f := range favorites {
		rows = append(rows, []string{f.Name, *gui.dz.PlayerInfoString(f.Target)})
	}
	ui.Table("favorites_table", []string{"Name", "Players"}, rows, &gui.selectedFavorite, 300)

	if gui.selectedFavorite != -1 {

		f := favorites[gui.selectedFavorite]
		ui.Label(f.Name)
		ui.Label(fmt.Sprintf("Address: %s", f.Address))
		ui.Separator()

		if ui.Button(fmt.Sprintf("connect_favorit"), "Connect") {
			gui.connectToServer(f.Name, f.Target)
		}
		if ui.Button("delete_favorite", "Remove Favorite") {
			gui.dz.Client.RemoveFavorite(f.Address)
			gui.selectedFavorite = -1
			gui.dz.ResetFavorites()
		}
	}
}
