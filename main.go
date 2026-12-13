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

	err := goi.Run(
		goi.Options{
			Title:  "Hello World",
			Width:  800,
			Height: 500,
			Theme:  &theme,
		}, gui.Run)
	if err != nil {
		panic(err)
	}
}
