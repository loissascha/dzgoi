package gui

import (
	"context"
	"fmt"
	"os"

	"github.com/loissascha/dzli"
	"github.com/loissascha/goi"
)

func (gui *gui) drawConnecting(ui *goi.UI) {

	ui.Label(fmt.Sprintf("Connecting to %s", gui.connectingServerName))

	p := ui.Theme.FontSize
	ui.Theme.FontSize = 58
	ui.Spinner(gui.connectingPhase)
	ui.Theme.FontSize = p

	if len(gui.connectingMissingMods) > 0 {
		ui.Separator()
		gui.drawLabelWithAccent(ui, "Missing Mods:")
		first := true
		for i, mod := range gui.connectingMissingMods {
			if first {
				ui.Separator()
			}
			first = false

			split := ui.Split(goi.Fixed(30), goi.Flex(1), goi.Fixed(150))

			if mod.clicked {
				split[0].Spinner("")
			}

			split[1].Label(mod.name)
			if split[2].Button(fmt.Sprintf("mod_%d", mod.id), "Open") {
				gui.connectingOpenFunc(context.TODO(), mod.id)
				gui.connectingMissingMods[i].clicked = true
			}
		}
	}
}

func (gui *gui) drawDirectConnect(ui *goi.UI) {
	gui.drawLabelWithAccent(ui, "Address")
	ui.TextField("address", "", &gui.directConnectAddress)

	ui.Separator()

	gui.drawLabelWithAccent(ui, "Game Port")
	ui.NumberField("game_port", &gui.directConnectGamePort, 0, 99999)

	gui.drawLabelWithAccent(ui, "Query Port")
	ui.NumberField("query_port", &gui.directConnectQueryPort, 0, 99999)

	ui.Separator()

	gui.drawLabelWithAccent(ui, "Favorites")
	ui.Checkbox("add_to_favorites", "Add to Favorites", &gui.directConnectAddToFavorites)
	if gui.directConnectAddToFavorites {
		ui.TextField("favorite_name", "Favorite Name", &gui.directConnectFavoriteName)
	}

	ui.Separator()

	btnSplit := ui.Split(goi.Flex(1), goi.Fixed(150))

	if btnSplit[1].Button("direct_connect_btn", "Connect") {
		fmt.Println("connect button pressed...")

		target, err := dzli.NewTarget(fmt.Sprintf("%s:%d", gui.directConnectAddress, gui.directConnectGamePort), gui.directConnectQueryPort)
		if err != nil {
			panic(err)
		}

		serverName := ""
		if gui.directConnectAddToFavorites {
			if gui.directConnectFavoriteName == "" {
				panic("Name is empty!")
			}
			serverName = gui.directConnectFavoriteName
			err := gui.dz.Client.AddFavorite(dzli.Favorite{
				Name:   gui.directConnectFavoriteName,
				Target: target,
			})
			if err != nil {
				panic(err)
			}
			fmt.Println("Added server to favorites.")
		}

		if serverName == "" {
			serverName = target.Address
		}

		gui.connectToServer(serverName, target)
	}
}

func (gui *gui) drawLabelWithAccent(ui *goi.UI, label string) {
	// p := ui.Theme.Text
	// ui.Theme.Text = ui.Theme.Accent
	ui.Label(label)
	// ui.Theme.Text = p
}

func (gui *gui) connectToServer(name string, target dzli.Target) {
	go func() {
		gui.connecting = true
		gui.connectingServerName = name
		gui.dz.Client.Connect(context.TODO(), target, dzli.ConnectOptions{
			OnProgress: func(e dzli.Event) {
				fmt.Println("__________")
				fmt.Println("Connect OnProgress. Phase:", e.Phase)
				gui.connectingPhase = string(e.Phase)
				fmt.Println("Ready:", e.Snapshot.Ready())
				fmt.Println("__________")

				if gui.connectingPhase == "handed_off" {
					fmt.Println("Succesfully started game. Closing launcher.")
					os.Exit(0)
				}
			},
			OnSubscriptions: func(ctx context.Context, snapshot dzli.Snapshot, open func(context.Context, uint64) error, refresh func() dzli.Snapshot) error {
				fmt.Println("Connect OnSubscriptions", snapshot)

				gui.connectingRefreshFunc = refresh
				gui.connectingOpenFunc = open

				missing_mods := []mod{}
				for _, i := range snapshot.Items {
					fmt.Println("Mod:", i.Mod.Name, "Ready:", i.Ready, "Reason:", i.Reason)
					if !i.Ready {
						missing_mods = append(missing_mods, mod{
							id:   i.Mod.ID,
							name: i.Mod.Name,
						})
					}
				}
				gui.connectingMissingMods = missing_mods

				return nil
			},
		})
	}()
}
