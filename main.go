package main

import (
	"github.com/maxence-charriere/go-app/v10/pkg/app"
	"github.com/mlctrez/imgtofactbp/pages"
)

func buildHandler() *app.Handler {
	return &app.Handler{
		Title:           "Image to Factorio Blueprint",
		Name:            "Image to Factorio Blueprint",
		ShortName:       "imgtofactbp",
		Description:     "Convert images to Factorio tile blueprint books.",
		BackgroundColor: "#0d1117",
		ThemeColor:      "#0d1117",
		Icon: app.Icon{
			Default: "/web/logo-192.png",
			Large:   "/web/logo-512.png",
			SVG:     "/web/icon.svg",
		},
		Styles: []string{
			"/web/style.css",
		},
	}
}

func main() {
	app.Route("/", app.NewZeroComponentFactory(&pages.Index{}))
	app.RunWhenOnBrowser()
	httpServer()
}
