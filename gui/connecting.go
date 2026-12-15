package gui

import (
	"context"
	"fmt"
	"os"

	"github.com/loissascha/dzli"
	"github.com/loissascha/goi"
)

func (gui *gui) drawConnecting(ui *goi.UI) {
	p := ui.Theme.FontSize
	ui.Theme.FontSize = 58
	ui.Spinner(gui.connecting_phase)
	ui.Theme.FontSize = p

	if len(gui.connecting_missing_mods) > 0 {
		ui.Separator()
		gui.draw_label_with_accent(ui, "Missing Mods:")
		first := true
		for i, mod := range gui.connecting_missing_mods {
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
				gui.connecting_open_func(context.TODO(), mod.id)
				gui.connecting_missing_mods[i].clicked = true
			}
		}
	}
}

func (gui *gui) drawDirectConnect(ui *goi.UI) {
	gui.draw_label_with_accent(ui, "Address")
	ui.TextField("address", "", &gui.direct_connect_address)

	ui.Separator()

	gui.draw_label_with_accent(ui, "Game Port")
	ui.NumberField("game_port", &gui.direct_connect_game_port, 0, 99999)

	gui.draw_label_with_accent(ui, "Query Port")
	ui.NumberField("query_port", &gui.direct_connect_query_port, 0, 99999)

	ui.Separator()

	gui.draw_label_with_accent(ui, "Favorites")
	ui.Checkbox("add_to_favorites", "Add to Favorites", &gui.direct_connect_add_to_favorites)
	if gui.direct_connect_add_to_favorites {
		ui.TextField("favorite_name", "Favorite Name", &gui.direct_connect_favorite_name)
	}

	ui.Separator()

	btnSplit := ui.Split(goi.Flex(1), goi.Fixed(150))

	if btnSplit[1].Button("direct_connect_btn", "Connect") {
		fmt.Println("connect button pressed...")

		target, err := dzli.NewTarget(fmt.Sprintf("%s:%d", gui.direct_connect_address, gui.direct_connect_game_port), gui.direct_connect_query_port)
		if err != nil {
			panic(err)
		}

		if gui.direct_connect_add_to_favorites {
			if gui.direct_connect_favorite_name == "" {
				panic("Name is empty!")
			}
			err := gui.dz.Client.AddFavorite(dzli.Favorite{
				Name:   gui.direct_connect_favorite_name,
				Target: target,
			})
			if err != nil {
				panic(err)
			}
			fmt.Println("Added server to favorites.")
		}

		gui.connect_to_server(target)
	}
}

func (gui *gui) draw_label_with_accent(ui *goi.UI, label string) {
	p := ui.Theme.Text
	ui.Theme.Text = ui.Theme.Accent
	ui.Label(label)
	ui.Theme.Text = p
}

func (gui *gui) connect_to_server(target dzli.Target) {
	go func() {
		gui.connecting = true
		gui.dz.Client.Connect(context.TODO(), target, dzli.ConnectOptions{
			OnProgress: func(e dzli.Event) {
				fmt.Println("__________")
				fmt.Println("Connect OnProgress. Phase:", e.Phase)
				gui.connecting_phase = string(e.Phase)
				fmt.Println("Ready:", e.Snapshot.Ready())
				fmt.Println("__________")

				if gui.connecting_phase == "handed_off" {
					fmt.Println("Succesfully started game. Closing launcher.")
					os.Exit(0)
				}
			},
			OnSubscriptions: func(ctx context.Context, snapshot dzli.Snapshot, open func(context.Context, uint64) error, refresh func() dzli.Snapshot) error {
				fmt.Println("Connect OnSubscriptions", snapshot)

				gui.connecting_refresh_func = refresh
				gui.connecting_open_func = open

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
				gui.connecting_missing_mods = missing_mods

				return nil
			},
		})
	}()
}
