package gui

import (
	"github.com/loissascha/dzli"
	"github.com/loissascha/goi"
)

func (gui *gui) drawProfile(ui *goi.UI) {
	cfg, err := gui.dz.Client.Config()
	if err != nil {
		ui.Label(err.Error())
		return
	}

	ui.GroupBox("Profile Name", func(u *goi.UI) {
		u.TextField("profile_name", "", &gui.profileName)
	})

	if cfg.Profile != gui.profileName {
		if ui.Button("save_proofileNa", "Save Changes") {
			err := gui.dz.Client.Setup(dzli.SetupOptions{
				Profile: gui.profileName,
			})
			if err != nil {
				panic(err)
			}
		}
	}
}
