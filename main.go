package main

import (
	"bytes"
	_ "embed"
	"flag"
	"fmt"
	"image"
	"image/png"

	"github.com/loissascha/dzgoi/dz"
	"github.com/loissascha/dzgoi/gui"
	"github.com/loissascha/goi"
)

//go:embed dzgoi.png
var iconData []byte

var version = "dev"

func main() {

	versionFlag := flag.Bool("version", false, "Show the version of dzgoi")

	flag.Parse()

	if *versionFlag {
		fmt.Println("Version:", version)
		return
	}

	// go func() {
	// 	checkForUpdate()
	// }()

	theme := goi.Light()
	if goi.PrefersDark() {
		theme = goi.Dark()
	}
	theme.Accent = goi.Color{
		R: 248,
		G: 116,
		B: 74,
		A: 255,
	}
	dz := dz.NewDZ()
	gui := gui.NewGUI(&theme, dz)

	icon := appIcon()

	app := goi.NewApp(goi.AppOptions{
		ID:                    "io.github.dzgoi",
		Name:                  "DZGOI",
		QuitOnLastWindowClose: true,
		Icon:                  icon,
	})
	app.OpenWindow(
		goi.Options{
			Title:       "DZGOI - DayZ Connection Helper",
			AppID:       "io.github.dzgoi",
			Icon:        icon,
			Width:       600,
			Height:      700,
			Theme:       &theme,
			Decorations: goi.DecorationsClient,
		},
		gui.Run,
	)
	err := app.Run()
	if err != nil {
		panic(err)
	}
}

func appIcon() image.Image {
	var icon image.Image
	var err error

	icon, err = png.Decode(bytes.NewReader(iconData))
	if err != nil {
		panic(err)
	}
	return icon
}
