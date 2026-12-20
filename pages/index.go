package pages

import (
	"bytes"
	"fmt"
	"image"
	"image/color"
	_ "image/gif"
	_ "image/jpeg"
	"sort"
	"strconv"
	"strings"

	"github.com/maxence-charriere/go-app/v10/pkg/app"
	"github.com/mlctrez/factbp/blueprint"
	"github.com/mlctrez/imgtofactbp/components/clipboard"
	"github.com/mlctrez/imgtofactbp/components/filepicker"
	"github.com/mlctrez/imgtofactbp/conversions"
	"github.com/nfnt/resize"
)

const (
	ImageRenderWidth  = 300
	MaxThreshold      = 65535
	DefaultThreshold  = 40000
	ThresholdStep     = 1
	defaultOrigSrc    = "/web/logo-512.png"
	defaultPreviewSrc = "/web/logobw-512.png"
)

type Index struct {
	app.Compo
	picker         *filepicker.FilePicker
	clipboard      *clipboard.Clipboard
	original       image.Image
	scaled         image.Image
	grayscale      image.Image
	thresholdValue uint32
	inverted       bool

	selectedTiles  map[string]bool
	selectedWidths map[int]bool

	uploadedSrc  string
	grayscaleSrc string
	previewSrc   string
	imageName    string
	imageDims    string

	statusMsg  string
	statusKind string // "", "ok", "error"

	dragDepth         int
	dragEnterListener app.Func
	dragOverListener  app.Func
	dragLeaveListener app.Func
	dropListener      app.Func
}

func (i *Index) ensureInit() {
	if i.picker == nil {
		i.picker = (&filepicker.FilePicker{ID: "hiddenFilePicker", Multiple: false}).Accept("image/*")
		i.clipboard = &clipboard.Clipboard{ID: "clipboard"}
		i.thresholdValue = DefaultThreshold
		i.selectedTiles = map[string]bool{"concrete": true}
		i.selectedWidths = map[int]bool{100: true}
		i.uploadedSrc = defaultOrigSrc
		i.grayscaleSrc = defaultPreviewSrc
		i.previewSrc = defaultPreviewSrc
	}
}

func (i *Index) OnNav(ctx app.Context) {
	p := ctx.Page()
	p.SetTitle("Image to Factorio Blueprint")
	p.SetAuthor("mlctrez")
	p.SetKeywords("factorio, blueprint, image, convert")
	p.SetDescription("A progressive web application for converting images to Factorio tile blueprints.")
}

var _ app.Navigator = (*Index)(nil)

func (i *Index) OnMount(ctx app.Context) {
	i.ensureInit()
	i.picker.Handle(ctx, i.imageChanged)
	i.clipboard.HandlePaste(ctx, "image/", i.imagePaste)
	i.mountDragAndDrop(ctx)
}

func (i *Index) OnDismount() {
	win := app.Window()
	if i.dragEnterListener != nil {
		win.Call("removeEventListener", "dragenter", i.dragEnterListener)
		i.dragEnterListener.Release()
		i.dragEnterListener = nil
	}
	if i.dragOverListener != nil {
		win.Call("removeEventListener", "dragover", i.dragOverListener)
		i.dragOverListener.Release()
		i.dragOverListener = nil
	}
	if i.dragLeaveListener != nil {
		win.Call("removeEventListener", "dragleave", i.dragLeaveListener)
		i.dragLeaveListener.Release()
		i.dragLeaveListener = nil
	}
	if i.dropListener != nil {
		win.Call("removeEventListener", "drop", i.dropListener)
		i.dropListener.Release()
		i.dropListener = nil
	}
}

func (i *Index) mountDragAndDrop(ctx app.Context) {
	setOverlay := func(active bool) {
		el := app.Window().GetElementByID("dropOverlay")
		if el.Truthy() {
			if active {
				el.Get("classList").Call("add", "drag-active")
			} else {
				el.Get("classList").Call("remove", "drag-active")
			}
		}
	}

	i.dragEnterListener = app.FuncOf(func(this app.Value, args []app.Value) interface{} {
		if len(args) > 0 {
			args[0].Call("preventDefault")
		}
		i.dragDepth++
		setOverlay(true)
		return nil
	})
	i.dragOverListener = app.FuncOf(func(this app.Value, args []app.Value) interface{} {
		if len(args) > 0 {
			args[0].Call("preventDefault")
		}
		return nil
	})
	i.dragLeaveListener = app.FuncOf(func(this app.Value, args []app.Value) interface{} {
		i.dragDepth--
		if i.dragDepth <= 0 {
			i.dragDepth = 0
			setOverlay(false)
		}
		return nil
	})
	i.dropListener = app.FuncOf(func(this app.Value, args []app.Value) interface{} {
		i.dragDepth = 0
		setOverlay(false)
		if len(args) == 0 {
			return nil
		}
		ev := args[0]
		ev.Call("preventDefault")
		dt := ev.Get("dataTransfer")
		if !dt.Truthy() {
			return nil
		}
		file := extractDroppedImage(dt)
		if file == nil {
			ctx.Dispatch(func(ctx app.Context) {
				i.setStatus("error", "Please drop a PNG, JPEG, or GIF image.")
			})
			return nil
		}
		filepicker.ReadFile(file, func(resp *filepicker.Response, err error) {
			ctx.Dispatch(func(ctx app.Context) {
				if err != nil {
					i.setStatus("error", "Failed to read dropped image.")
					return
				}
				name := resp.Name
				if name == "" {
					name = "dropped image"
				}
				i.loadImageData(resp.Data, name)
			})
		})
		return nil
	})

	win := app.Window()
	win.Call("addEventListener", "dragenter", i.dragEnterListener)
	win.Call("addEventListener", "dragover", i.dragOverListener)
	win.Call("addEventListener", "dragleave", i.dragLeaveListener)
	win.Call("addEventListener", "drop", i.dropListener)
}

func extractDroppedImage(dt app.Value) app.Value {
	files := dt.Get("files")
	if files.Truthy() {
		n := files.Length()
		for idx := 0; idx < n; idx++ {
			f := files.Index(idx)
			ft := f.Get("type").String()
			if ft == "" || strings.HasPrefix(ft, "image/") {
				return f
			}
		}
	}
	items := dt.Get("items")
	if items.Truthy() {
		n := items.Length()
		for idx := 0; idx < n; idx++ {
			item := items.Index(idx)
			if item.Get("kind").String() != "file" {
				continue
			}
			t := item.Get("type").String()
			if t == "" || strings.HasPrefix(t, "image/") {
				f := item.Call("getAsFile")
				if f.Truthy() {
					return f
				}
			}
		}
	}
	return nil
}

func (i *Index) setStatus(kind, msg string) {
	i.statusKind = kind
	i.statusMsg = msg
}

func (i *Index) imageChanged(file *filepicker.Response) {
	name := file.Name
	if name == "" {
		name = "uploaded image"
	}
	i.loadImageData(file.Data, name)
}

func (i *Index) imagePaste(data *clipboard.PasteData) {
	i.loadImageData(data.Data, "clipboard image")
}

func (i *Index) loadImageData(dataURL, sourceName string) {
	img, _, err := conversions.Base64ToImage(dataURL)
	if err != nil {
		i.setStatus("error", "Could not decode image — please use PNG, JPEG, or GIF.")
		return
	}
	i.original = img
	b := img.Bounds()
	i.imageName = sourceName
	i.imageDims = fmt.Sprintf("%d × %d px", b.Dx(), b.Dy())
	i.renderImages()
	i.setStatus("ok", fmt.Sprintf("Loaded %s (%s).", i.imageName, i.imageDims))
}

func (i *Index) renderImages() {
	i.scaled = resize.Resize(ImageRenderWidth, 0, i.original, resize.Lanczos3)
	i.uploadedSrc = conversions.ImageToBase64(i.scaled)
	grayScale, _ := conversions.GrayScale(i.scaled)
	i.grayscale = grayScale
	i.grayscaleSrc = conversions.ImageToBase64(grayScale)
	i.renderPreview()
}

func (i *Index) renderPreview() {
	if i.grayscale == nil {
		return
	}
	img := i.grayscale
	preview := image.NewGray(img.Bounds())
	onColor := color.White
	offColor := color.Black
	if i.inverted {
		onColor = color.Black
		offColor = color.White
	}
	for x := 0; x < img.Bounds().Max.X; x++ {
		for y := 0; y < img.Bounds().Max.Y; y++ {
			r, _, _, _ := img.At(x, y).RGBA()
			if r > i.thresholdValue {
				preview.Set(x, y, onColor)
			} else {
				preview.Set(x, y, offColor)
			}
		}
	}
	i.previewSrc = conversions.ImageToBase64(preview)
}

func (i *Index) activeTiles() []string {
	var out []string
	for t, on := range i.selectedTiles {
		if on {
			out = append(out, t)
		}
	}
	sort.Strings(out)
	return out
}

func (i *Index) activeWidths() []int {
	var out []int
	for w, on := range i.selectedWidths {
		if on {
			out = append(out, w)
		}
	}
	sort.Ints(out)
	return out
}

func (i *Index) copyBlueprintBook(ctx app.Context, e app.Event) {
	if i.grayscale == nil {
		i.setStatus("error", "Load an image first (click Original, drop a file, or paste with Ctrl+V).")
		return
	}

	tiles := i.activeTiles()
	widths := i.activeWidths()
	if len(tiles) == 0 {
		i.setStatus("error", "Select at least one tile type.")
		return
	}
	if len(widths) == 0 {
		i.setStatus("error", "Select at least one blueprint width.")
		return
	}

	encoded, count, err := BuildBlueprintBook(i.grayscale, i.thresholdValue, i.inverted, tiles, widths)
	if err != nil {
		i.setStatus("error", fmt.Sprintf("Failed to generate blueprint: %v", err))
		return
	}

	sizeLabel := formatBytes(len(encoded))
	bpWord := "blueprints"
	if count == 1 {
		bpWord = "blueprint"
	}

	i.clipboard.WriteText(encoded, func(err error) {
		ctx.Dispatch(func(ctx app.Context) {
			if err != nil {
				i.setStatus("error", fmt.Sprintf("Generated %d %s (%s), but clipboard copy failed: %v", count, bpWord, sizeLabel, err))
				return
			}
			i.setStatus("ok", fmt.Sprintf("Copied %d %s (%s) to clipboard.", count, bpWord, sizeLabel))
		})
	})
}

func formatBytes(n int) string {
	if n < 1024 {
		return fmt.Sprintf("%d B", n)
	}
	return fmt.Sprintf("%.1f KB", float64(n)/1024.0)
}

func sp(in string) *string {
	return &in
}

// BuildBlueprintBook builds and encodes a Factorio blueprint book string from a grayscale image.
func BuildBlueprintBook(grayscale image.Image, threshold uint32, inverted bool, tiles []string, widths []int) (string, int, error) {
	sortedTiles := append([]string(nil), tiles...)
	sort.Strings(sortedTiles)
	sortedWidths := append([]int(nil), widths...)
	sort.Ints(sortedWidths)

	container := &blueprint.Container{
		Book: &blueprint.Book{},
	}
	container.Book.Label = sp("Image to Blueprint")

	widthsStr := make([]string, 0, len(sortedWidths))
	for _, w := range sortedWidths {
		widthsStr = append(widthsStr, strconv.Itoa(w))
	}
	description := "Image to Blueprint book generated from https://mlctrez.github.io/imgtofactbp/\n\n" +
		fmt.Sprintf("tiles : %s\n", strings.Join(sortedTiles, ", ")) +
		fmt.Sprintf("widths : %s\n", strings.Join(widthsStr, ", "))
	container.Book.Description = sp(description)

	totalBlueprints := 0
	for _, tileLoop := range sortedTiles {
		tile := tileLoop
		tileBook := &blueprint.Book{}
		tileBook.Label = &tile

		for _, widthLoop := range sortedWidths {
			width := widthLoop
			resized := conversions.ResizeWidth(grayscale, width)
			bp := buildBlueprint(fmt.Sprintf("width-%d", width), resized, func(r, g, b, a uint32) string {
				if inverted {
					if r > threshold {
						return tile
					}
					return ""
				}
				if r > threshold {
					return ""
				}
				return tile
			})
			tileBook.AddBlueprint(bp)
			totalBlueprints++
		}
		container.Book.AddBook(tileBook)
	}

	output := &bytes.Buffer{}
	if err := container.Write(output); err != nil {
		return "", 0, err
	}
	return output.String(), totalBlueprints, nil
}

func buildBlueprint(label string, img image.Image, tileAt func(r, g, b, a uint32) string) *blueprint.Blueprint {
	blue := &blueprint.Blueprint{}
	blue.Label = &label
	for x := 0; x < img.Bounds().Max.X; x++ {
		for y := 0; y < img.Bounds().Max.Y; y++ {
			name := tileAt(img.At(x, y).RGBA())
			if name != "" {
				blue.AddTile(blueprint.TileWithPosition(name, float64(x), float64(y)))
			}
		}
	}
	return blue
}

func (i *Index) Render() app.UI {
	i.ensureInit()
	pct := int(float64(i.thresholdValue) / float64(MaxThreshold) * 100.0)

	return app.Div().Class("page-shell").Body(
		&AppUpdateBanner{},
		app.Div().ID("dropOverlay").Class("drop-overlay").Body(
			app.Div().Class("drop-overlay-box").Body(
				app.Div().Class("drop-overlay-title").Text("Drop image to convert"),
				app.Div().Class("drop-overlay-sub").Text("PNG, JPEG, or GIF"),
			),
		),
		i.picker,
		i.clipboard,
		app.Header().Class("app-header").Body(
			app.Div().Class("header-inner").Body(
				app.Div().Class("brand").Body(
					app.Img().Class("brand-icon").Src("/web/icon.svg").Alt(""),
					app.Div().Body(
						app.H1().Class("brand-name").Text("imgtofactbp"),
						app.P().Class("brand-sub").Text("Image to Factorio tile blueprint converter"),
					),
				),
				app.A().Class("btn btn-ghost").Href("https://github.com/mlctrez/imgtofactbp").
					Target("_blank").Rel("noopener noreferrer").Title("View source on GitHub").
					Body(
						app.Raw(GitHubSvg),
						app.Span().Text("GitHub"),
					),
			),
		),
		app.Main().Class("main-content").Body(
			instructionsCard(),
			app.Section().Class("card upload-bar").Body(
				app.Div().Class("upload-bar-left").Body(
					app.Button().Type("button").ID("chooseImageBtn").Class("btn btn-secondary").
						Text("Choose image").
						OnClick(func(ctx app.Context, e app.Event) { i.picker.Open() }),
					app.Span().Class("upload-hint").Text("Click Original, drop an image anywhere, or press Ctrl+V / ⌘V to paste"),
				),
				app.If(i.imageName != "", func() app.UI {
					return app.Div().Class("image-meta").Body(
						app.Span().Class("meta-pill").Text(i.imageName),
						app.Span().Class("meta-dims").Text(i.imageDims),
					)
				}),
			),
			app.Section().Class("preview-grid").Body(
				app.Div().ID("uploadCard").Class("card preview-card preview-card-interactive").
					OnClick(func(ctx app.Context, e app.Event) { i.picker.Open() }).
					Body(
						app.Div().Class("preview-card-head").Body(
							app.Span().Class("preview-title").Text("Original"),
							app.Span().Class("preview-hint").Text("Click, drop, or paste"),
						),
						app.Div().Class("preview-frame").Body(
							app.Img().ID("uploadedImage").Class("preview-img").Src(i.uploadedSrc).Alt("Original image"),
						),
					),
				app.Div().Class("card preview-card").Body(
					app.Div().Class("preview-card-head").Body(
						app.Span().Class("preview-title").Text("Grayscale"),
						app.Span().Class("preview-hint").Text("16-bit luminance"),
					),
					app.Div().Class("preview-frame").Body(
						app.Img().ID("grayScaleImage").Class("preview-img").Src(i.grayscaleSrc).Alt("Grayscale preview"),
					),
				),
				app.Div().Class("card preview-card").Body(
					app.Div().Class("preview-card-head").Body(
						app.Span().Class("preview-title").Text("Blueprint preview"),
						app.Span().Class("preview-hint").Text("Dark pixels = placed tiles"),
					),
					app.Div().Class("preview-frame").Body(
						app.Img().ID("blueprintRender").Class("preview-img").Src(i.previewSrc).Alt("Blueprint tile preview"),
					),
				),
			),
			app.Section().Class("card threshold-card").Body(
				app.Div().Class("threshold-top").Body(
					app.Div().Class("threshold-label-group").Body(
						app.Label().For("threshold").Class("section-title").Text("Threshold"),
						app.Span().ID("thresholdValue").Class("mono-badge").
							Text(fmt.Sprintf("%d%% · %d / %d", pct, i.thresholdValue, MaxThreshold)),
					),
					app.Label().Class("toggle-pill").Body(
						app.Input().Type("checkbox").ID("invert").Checked(i.inverted).
							OnChange(func(ctx app.Context, e app.Event) {
								i.inverted = ctx.JSSrc().Get("checked").Bool()
								i.renderPreview()
							}),
						app.Span().Text("Invert image"),
					),
				),
				app.Input().Type("range").ID("threshold").Class("range-slider").
					Min("0").Max(strconv.Itoa(MaxThreshold)).Step(float64(ThresholdStep)).
					Value(strconv.FormatUint(uint64(i.thresholdValue), 10)).
					OnInput(func(ctx app.Context, e app.Event) {
						v, err := strconv.ParseUint(ctx.JSSrc().Get("value").String(), 10, 32)
						if err == nil {
							i.thresholdValue = uint32(v)
							i.renderPreview()
						}
					}),
			),
			app.Section().Class("options-grid").Body(
				app.Div().Class("card option-card").Body(
					app.Div().Class("option-card-head").Body(
						app.Div().Class("option-title-row").Body(
							app.H2().Class("section-title").Text("Tile types"),
							app.Span().Class("mono-badge").
								Text(fmt.Sprintf("%d / %d", len(i.activeTiles()), len(tileTypes()))),
						),
						app.Div().Class("quick-actions").Body(
							app.Button().Type("button").ID("tilesAll").Class("btn btn-ghost btn-sm").Text("All").
								OnClick(func(ctx app.Context, e app.Event) {
									for _, t := range tileTypes() {
										i.selectedTiles[t] = true
									}
								}),
							app.Button().Type("button").ID("tilesNone").Class("btn btn-ghost btn-sm").Text("None").
								OnClick(func(ctx app.Context, e app.Event) {
									i.selectedTiles = map[string]bool{}
								}),
						),
					),
					app.Div().Class("pill-grid pill-grid-tiles").Body(i.tileCheckBoxes()...),
				),
				app.Div().Class("card option-card").Body(
					app.Div().Class("option-card-head").Body(
						app.Div().Class("option-title-row").Body(
							app.H2().Class("section-title").Text("Blueprint widths"),
							app.Span().Class("mono-badge").
								Text(fmt.Sprintf("%d / %d", len(i.activeWidths()), len(blueprintWidths()))),
						),
						app.Div().Class("quick-actions").Body(
							app.Button().Type("button").ID("widthsAll").Class("btn btn-ghost btn-sm").Text("All").
								OnClick(func(ctx app.Context, e app.Event) {
									for _, w := range blueprintWidths() {
										i.selectedWidths[w] = true
									}
								}),
							app.Button().Type("button").ID("widthsNone").Class("btn btn-ghost btn-sm").Text("None").
								OnClick(func(ctx app.Context, e app.Event) {
									i.selectedWidths = map[int]bool{}
								}),
						),
					),
					app.Div().Class("pill-grid pill-grid-widths").Body(i.widthCheckBoxes()...),
				),
			),
			app.Section().Class("card action-bar").Body(
				app.Button().Type("button").ID("blueprint").Class("btn btn-primary btn-lg").
					OnClick(i.copyBlueprintBook).
					Body(app.Span().Text("Copy blueprint")),
				app.Div().ID("statusMsg").Class("status-msg status-"+i.statusKind).
					Attr("role", "status").Attr("aria-live", "polite").
					Text(i.statusMsg),
			),
		),
	)
}

func (i *Index) tileCheckBoxes() []app.UI {
	tiles := tileTypes()
	content := make([]app.UI, 0, len(tiles))
	for _, tileLoop := range tiles {
		tile := tileLoop
		checked := i.selectedTiles[tile]
		cls := "choice-pill"
		if checked {
			cls += " choice-pill-checked"
		}
		content = append(content, app.Label().Class(cls).Body(
			app.Input().Type("checkbox").ID("tile-"+tile).Checked(checked).
				OnChange(func(ctx app.Context, e app.Event) {
					i.selectedTiles[tile] = ctx.JSSrc().Get("checked").Bool()
				}),
			app.Span().Text(tile),
		))
	}
	return content
}

func (i *Index) widthCheckBoxes() []app.UI {
	widths := blueprintWidths()
	content := make([]app.UI, 0, len(widths))
	for _, widthLoop := range widths {
		width := widthLoop
		checked := i.selectedWidths[width]
		cls := "choice-pill choice-pill-compact"
		if checked {
			cls += " choice-pill-checked"
		}
		content = append(content, app.Label().Class(cls).Body(
			app.Input().Type("checkbox").ID(fmt.Sprintf("width-%d", width)).Checked(checked).
				OnChange(func(ctx app.Context, e app.Event) {
					i.selectedWidths[width] = ctx.JSSrc().Get("checked").Bool()
				}),
			app.Span().Text(strconv.Itoa(width)),
		))
	}
	return content
}

const GitHubSvg = `<svg width="18" height="18" aria-hidden="true" viewBox="0 0 16 16" fill="currentColor">
    <path fill-rule="evenodd" d="M8 0C3.58 0 0 3.58 0 8c0 3.54 2.29 6.53 5.47 7.59.4.07.55-.17.55-.38 0-.19-.01-.82-.01-1.49-2.01.37-2.53-.49-2.69-.94-.09-.23-.48-.94-.82-1.13-.28-.15-.68-.52-.01-.53.63-.01 1.08.58 1.23.82.72 1.21 1.87.87 2.33.66.07-.52.28-.87.51-1.07-1.78-.2-3.64-.89-3.64-3.95 0-.87.31-1.59.82-2.15-.08-.2-.36-1.02.08-2.12 0 0 .67-.21 2.2.82.64-.18 1.32-.27 2-.27.68 0 1.36.09 2 .27 1.53-1.04 2.2-.82 2.2-.82.44 1.1.16 1.92.08 2.12.51.56.82 1.27.82 2.15 0 3.07-1.87 3.75-3.65 3.95.29.25.54.73.54 1.48 0 1.07-.01 1.93-.01 2.2 0 .21.15.46.55.38A8.013 8.013 0 0016 8c0-4.42-3.58-8-8-8z"></path>
</svg>`

func tileTypes() []string {
	return []string{
		"landfill", "stone-path", "concrete", "refined-concrete",
		"hazard-concrete-left", "hazard-concrete-right",
		"refined-hazard-concrete-left", "refined-hazard-concrete-right",
		"foundation", "space-platform-foundation",
	}
}

func blueprintWidths() (result []int) {
	for i := 20; i <= 400; i += 20 {
		result = append(result, i)
	}
	return
}
