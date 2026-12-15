package main

import (
	"github.com/loissascha/dzgoi/dz"
	"github.com/loissascha/dzgoi/gui"
	"github.com/loissascha/goi"
)

func main() {
	theme := goi.Dark()
	dz := dz.NewDZ()
	gui := gui.NewGUI(&theme, dz)

	app := goi.NewApp(goi.AppOptions{
		ID:                    "com.dzgoi.app",
		Name:                  "DZGOI",
		QuitOnLastWindowClose: true,
	})
	app.OpenWindow(
		goi.Options{
			Title:       "DZGOI - DayZ Connection Helper",
			AppID:       "com.dzgoi.app",
			Width:       600,
			Height:      800,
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
