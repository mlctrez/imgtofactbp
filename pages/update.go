package pages

import "github.com/maxence-charriere/go-app/v10/pkg/app"

// AppUpdateBanner shows a dark-mode banner when a newer PWA version is available.
type AppUpdateBanner struct {
	app.Compo
	show bool
}

func (d *AppUpdateBanner) OnAppUpdate(ctx app.Context) {
	if ctx.AppUpdateAvailable() {
		d.show = true
	}
}

func (d *AppUpdateBanner) Render() app.UI {
	if !d.show {
		return app.Div().Class("update-banner hidden")
	}
	return app.Div().ID("appUpdateBanner").Class("update-banner").Body(
		app.Span().Text("A new version is available."),
		app.Div().Class("update-banner-actions").Body(
			app.Button().Type("button").Class("btn btn-primary btn-sm").Text("Refresh").
				OnClick(func(ctx app.Context, e app.Event) {
					ctx.Reload()
				}),
			app.Button().Type("button").Class("btn btn-ghost btn-sm").Text("Later").
				OnClick(func(ctx app.Context, e app.Event) {
					d.show = false
				}),
		),
	)
}
