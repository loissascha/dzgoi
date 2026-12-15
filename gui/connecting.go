package gui

import (
	"context"
	"fmt"

	"github.com/loissascha/dzli"
	"github.com/loissascha/goi"
)

func (gui *gui) drawConnecting(ui *goi.UI) {
	ui.Label(fmt.Sprintf("Phase: %s", gui.connecting_phase))
}

func (gui *gui) connect_to_server(target dzli.Target) {
	gui.connecting = true
	gui.dz.Client.Connect(context.TODO(), target, dzli.ConnectOptions{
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
