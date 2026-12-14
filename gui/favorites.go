package gui

import (
	"context"
	"fmt"

	"github.com/loissascha/dzli"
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
			gui.connecting = true
			gui.dz.Client.Connect(context.TODO(), f.Target, dzli.ConnectOptions{
				OnProgress: func(e dzli.Event) {
					fmt.Println("__________")
					fmt.Println("Connect OnProgress. Phase:", e.Phase)
					gui.connecting_phase = string(e.Phase)
					fmt.Println("Ready:", e.Snapshot.Ready())
					for _, i := range e.Snapshot.Items {
						fmt.Println("Mod:", i.Mod.Name)
					}
					fmt.Println("__________")
				},
				OnSubscriptions: func(ctx context.Context, snapshot dzli.Snapshot, open func(context.Context, uint64) error, refresh func() dzli.Snapshot) error {
					fmt.Println("Connect OnSubscriptions", snapshot)
					return nil
				},
			})
		}
		ui.Separator()
	}
}
