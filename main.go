package main

import (
	"github.com/loissascha/dzgoi/gui"
	"github.com/loissascha/goi"
)

func main() {
	theme := goi.Dark()
	gui := gui.NewGUI(&theme)

	err := goi.Run(
		goi.Options{
			Title:  "Hello World",
			Width:  500,
			Height: 500,
			Theme:  &theme,
		}, gui.Run)
	if err != nil {
		panic(err)
	}
}
