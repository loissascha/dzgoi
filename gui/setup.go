package gui

import (
	"fmt"
	"runtime"
	"strings"

	"github.com/loissascha/dzgoi/dz"
	"github.com/loissascha/dzli"
	"github.com/loissascha/goi"
)

type setup struct {
	step int

	dz     *dz.DZ
	config dzli.Config

	selected_steam_root  int
	selected_steam_lib   int
	steam_root           string
	steam_executable_str string
	steam_lib            string
	player_name          string
}

func NewSetup(dz *dz.DZ) *setup {
	return &setup{
		step: 1,
		dz:   dz,

		selected_steam_root: -1,
		selected_steam_lib:  -1,
	}
}

func (setup *setup) saveSettings() {
	err := setup.dz.Client.Setup(dzli.SetupOptions{
		SteamRoot: setup.steam_root,
		SteamExe:  setup.steam_executable_str,
		Library:   setup.steam_lib,
		Profile:   setup.player_name,
	})
	if err != nil {
		panic(err)
	}
}

func (setup *setup) draw(ui *goi.UI) {
	ui.Label(fmt.Sprintf("Setup Step %d", setup.step))

	switch setup.step {
	case 1:
		d := setup.dz.Discover()
		ui.Label("Select Steam installation")

		ui.ListView("steam_root_list", d.Roots, &setup.selected_steam_root, 300)

		if setup.selected_steam_root > -1 {
			if ui.Button("confirm_root", "Next Step") {
				setup.step = 2
				setup.steam_root = d.Roots[setup.selected_steam_root]
			}
		}
	case 2:
		d := setup.dz.Discover()
		ui.Label("Path to Steam executable")

		if setup.steam_executable_str == "" && d.SteamExe != "" {
			setup.steam_executable_str = d.SteamExe
		}

		ui.TextField("steam_exec", "Steam Executable", &setup.steam_executable_str)

		if setup.steam_executable_str != "" {
			if ui.Button("confirm_exec", "Next Step") {
				setup.step = 3
			}
		}
	case 3:
		d := setup.dz.Discover()
		ui.Label("Select Steam Library containing DayZ")

		libraries := []string{}
		for _, root := range d.Roots {
			libs, err := dzli.DayZLibraries(root)
			if err != nil {
				continue
			}
			libraries = append(libraries, libs...)
		}

		ui.ListView("steam_lib_list", libraries, &setup.selected_steam_lib, 300)

		if setup.selected_steam_lib > -1 {
			if ui.Button("lib_button", "Next Step") {
				setup.step = 4
				setup.steam_lib = libraries[setup.selected_steam_lib]
			}
		}
	case 4:
		ui.Label("DayZ player/profile name")

		ui.TextField("playername", "", &setup.player_name)

		if len(strings.TrimSpace(setup.player_name)) > 3 {
			if ui.Button("player_name_conf", "Next Step") {
				setup.step = 5
				setup.saveSettings()
			}
		}
	case 5:
		ui.Label("Setup successful")
		switch runtime.GOOS {
		case "linux":
			ui.Label("In Steam, enable Proton for DayZ and install the Proton BattlEye Runtime.")
		case "windows":
			ui.Label("Use a writable NTFS drive for DayZ and keep Workshop mods on local drives.")
		}
		ui.Label("Launch DayZ once through Steam!")
		ui.Label("Choose the DayZ client rather than the launcher.")
		ui.Label("Please restart this Program!")
	}
}
