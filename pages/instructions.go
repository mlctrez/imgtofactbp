package pages

import "github.com/maxence-charriere/go-app/v10/pkg/app"

// instructionsCard renders the compact "How to use" steps.
func instructionsCard() app.UI {
	steps := [][]string{
		{"Load an image", "Click Original, drop a file anywhere on the page, or paste with Ctrl+V / ⌘V. PNG, JPEG, and GIF are supported."},
		{"Tune the preview", "Move the Threshold slider, and tick Invert if needed, until the Blueprint preview looks right. Dark pixels become placed tiles."},
		{"Choose tiles and widths", "Pick the tile types and blueprint widths you want to generate."},
		{"Copy into Factorio", "Click Copy blueprint, then open the Blueprint Library in Factorio (B), choose Import string, and paste."},
	}
	items := make([]app.UI, 0, len(steps))
	for _, s := range steps {
		items = append(items, app.Li().Class("howto-step").Body(
			app.Span().Class("howto-title").Text(s[0]),
			app.Span().Class("howto-text").Text(s[1]),
		))
	}
	return app.Section().ID("howToUse").Class("card howto-card").Body(
		app.H2().Class("section-title").Text("How to use"),
		app.Ol().Class("howto-steps").Body(items...),
	)
}
