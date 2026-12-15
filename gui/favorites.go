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

	if len(favorites) == 0 {
		ui.Label("No Favorites yet.")
	}

	for i, f := range favorites {
		split := ui.Split(goi.Flex(1), goi.Fixed(100))

		split[0].Label(fmt.Sprintf("%s  |  %s  |  %s", f.Name, gui.dz.PlayerInfoString(f.Target), f.Address))
		if split[1].Button(fmt.Sprintf("connect_favorit_%d", i), "Connect") {
			fmt.Println("Connect to", f.Name)
			gui.connectToServer(f.Name, f.Target)
		}
		ui.Separator()
	}
}
