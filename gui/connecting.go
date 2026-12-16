package gui

import (
	"context"
	"fmt"
	"os"
	"time"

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
		ui.GroupBox("Missing Mods", func(u *goi.UI) {
			first := true
			for i, mod := range gui.connectingMissingMods {
				if first {
					u.Separator()
				}
				first = false

				split := u.Split(goi.Fixed(30), goi.Flex(1), goi.Fixed(150))

				if mod.clicked {
					split[0].Spinner("")
				}

				split[1].Label(mod.name)
				if split[2].Button(fmt.Sprintf("mod_%d", mod.id), "Open") {
					gui.connectingOpenFunc(context.TODO(), mod.id)
					gui.connectingMissingMods[i].clicked = true
				}
			}
		})
	}
}

func (gui *gui) drawDirectConnect(ui *goi.UI) {

	ui.GroupBox("Address", func(u *goi.UI) {
		u.TextField("address", "", &gui.directConnectAddress)
	})

	split := ui.Split(goi.Flex(1), goi.Flex(1))

	split[0].GroupBox("Game Port", func(u *goi.UI) {
		u.NumberField("game_port", &gui.directConnectGamePort, 0, 99999)
	})

	split[1].GroupBox("Query Port", func(u *goi.UI) {
		u.NumberField("query_port", &gui.directConnectQueryPort, 0, 99999)
	})

	ui.GroupBox("Favorites", func(u *goi.UI) {
		u.Checkbox("add_to_favorites", "Add to Favorites", &gui.directConnectAddToFavorites)
		if gui.directConnectAddToFavorites {
			u.TextField("favorite_name", "Favorite Name", &gui.directConnectFavoriteName)
		}
	})

	btnSplit := ui.Split(goi.Flex(1), goi.Fixed(150))

	if btnSplit[1].Button("direct_connect_btn", "Connect") {

		if gui.directConnectAddress == "" {
			ui.Toast("Please provide a connection address", 10*time.Second)
			return
		}

		if gui.directConnectAddToFavorites {
			if gui.directConnectFavoriteName == "" {
				ui.Toast("Please set a name to add this server to favorites!", 10*time.Second)
				return
			}
		}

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
		err := gui.dz.Client.Connect(context.TODO(), target, dzli.ConnectOptions{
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
		if err != nil {
			panic(err)
		}
	}()
}
