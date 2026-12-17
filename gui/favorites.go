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
	columns := []goi.TableColumn{
		{Title: "Name"},
		{Title: "Players", Width: goi.Fixed(130), Align: goi.AlignRight, HeaderAlign: goi.AlignRight},
	}
	ui.Table("favorites_table", columns, rows, &gui.selectedFavorite, 300, goi.TableStyle{
		HeaderSeparator: ui.Theme.Hover,
		RowSeparator:    ui.Theme.Hover,
		ColumnSeparator: ui.Theme.Hover,
	})

	if gui.selectedFavorite != -1 {
		f := favorites[gui.selectedFavorite]

		ui.GroupBox(f.Name, func(u *goi.UI) {
			u.Label(fmt.Sprintf("Address: %s", f.Address))
			u.Label(fmt.Sprintf("Players: %s", *gui.dz.PlayerInfoString(f.Target)))
			u.Separator()

			if u.Button(fmt.Sprintf("connect_favorit"), "Connect") {
				gui.connectToServer(f.Name, f.Target)
			}
			if u.Button("delete_favorite", "Remove Favorite") {
				gui.dz.Client.RemoveFavorite(f.Address)
				gui.selectedFavorite = -1
				gui.dz.ResetFavorites()
			}
		}, goi.PanelStyle{
			Background:  goi.Solid(ui.Theme.Background),
			Radius:      ui.Theme.Radius,
			Padding:     ui.Theme.Padding,
			BorderWidth: 1,
			BorderColor: ui.Theme.Surface,
		})

	}
}
