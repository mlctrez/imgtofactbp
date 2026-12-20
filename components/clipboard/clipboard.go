package clipboard

import (
	"errors"
	"fmt"
	"strings"

	"github.com/maxence-charriere/go-app/v10/pkg/app"
)

// Clipboard allows copy and paste operations as go-app Actions.
//
// ID is required.
type Clipboard struct {
	app.Compo
	ID            string
	pasteListener app.Func
}

// PasteData is the type and data pasted into the clipboard.
type PasteData struct {
	Type string
	Data string
}

func (pd *PasteData) String() string {
	sd := pd.Data
	if len(pd.Data) > 201 {
		sd = sd[:200] + " ..truncated.."
	}
	return fmt.Sprintf("&PasteData {Type:%q, Data:%q}", pd.Type, sd)
}

func (c *Clipboard) Render() app.UI {
	if c.ID == "" {
		panic("Clipboard must have an ID set")
	}
	return app.Div().ID(c.ID).Style("display", "none")
}

// WriteText writes text to the clipboard and invokes onDone with any error.
func (c *Clipboard) WriteText(value string, onDone func(err error)) {
	nav := app.Window().Get("navigator")
	if nav.Truthy() {
		cb := nav.Get("clipboard")
		if cb.Truthy() && cb.Get("writeText").Truthy() {
			promise := cb.Call("writeText", value)
			var onResolve, onReject app.Func
			onResolve = app.FuncOf(func(this app.Value, args []app.Value) interface{} {
				onResolve.Release()
				onReject.Release()
				if onDone != nil {
					onDone(nil)
				}
				return nil
			})
			onReject = app.FuncOf(func(this app.Value, args []app.Value) interface{} {
				onResolve.Release()
				onReject.Release()
				if copyFallback(value) {
					if onDone != nil {
						onDone(nil)
					}
					return nil
				}
				msg := "clipboard write denied"
				if len(args) > 0 && args[0].Truthy() {
					msg = args[0].Call("toString").String()
				}
				if onDone != nil {
					onDone(errors.New(msg))
				}
				return nil
			})
			promise.Call("then", onResolve, onReject)
			return
		}
	}
	if copyFallback(value) {
		if onDone != nil {
			onDone(nil)
		}
		return
	}
	if onDone != nil {
		onDone(errors.New("clipboard API unavailable"))
	}
}

func copyFallback(value string) bool {
	doc := app.Window().Get("document")
	if !doc.Truthy() {
		return false
	}
	ta := doc.Call("createElement", "textarea")
	ta.Set("value", value)
	ta.Get("style").Set("position", "fixed")
	ta.Get("style").Set("opacity", "0")
	body := doc.Get("body")
	body.Call("appendChild", ta)
	ta.Call("focus")
	ta.Call("select")
	ok := doc.Call("execCommand", "copy").Bool()
	body.Call("removeChild", ta)
	return ok
}

func (c *Clipboard) OnMount(ctx app.Context) {
	// Attach directly to window with app.FuncOf so we read clipboardData
	// synchronously during the paste event before the browser clears it.
	// go-app's Window().AddEventListener dispatches asynchronously via Emit,
	// by which time e.clipboardData.items is already empty.
	c.pasteListener = app.FuncOf(func(this app.Value, args []app.Value) interface{} {
		if len(args) == 0 {
			return nil
		}
		c.handlePasteEvent(ctx, args[0])
		return nil
	})
	app.Window().Call("addEventListener", "paste", c.pasteListener)
}

func (c *Clipboard) OnDismount() {
	if c.pasteListener != nil {
		app.Window().Call("removeEventListener", "paste", c.pasteListener)
		c.pasteListener.Release()
		c.pasteListener = nil
	}
}

func (c *Clipboard) handlePasteEvent(ctx app.Context, event app.Value) {
	cd := event.Get("clipboardData")
	if !cd.Truthy() {
		return
	}

	file, mimeType := extractImageFile(cd)
	if file == nil {
		return
	}

	event.Call("preventDefault")

	reader := app.Window().Get("FileReader").New()
	var onLoadEnd app.Func
	onLoadEnd = app.FuncOf(func(this app.Value, args []app.Value) interface{} {
		defer onLoadEnd.Release()
		if reader.Get("error").Truthy() {
			return nil
		}
		dataURL := reader.Get("result").String()
		if mimeType == "" && strings.HasPrefix(dataURL, "data:") {
			if idx := strings.Index(dataURL, ";"); idx > 5 {
				mimeType = dataURL[5:idx]
			}
		}
		ctx.NewActionWithValue("Clipboard:paste", &PasteData{
			Type: mimeType,
			Data: dataURL,
		}, app.Tag{Name: "id", Value: c.ID})
		return nil
	})
	reader.Set("onloadend", onLoadEnd)
	reader.Call("readAsDataURL", file)
}

// extractImageFile synchronously grabs the first image/* File from clipboardData.items
// or falls back to clipboardData.files.
func extractImageFile(cd app.Value) (app.Value, string) {
	items := cd.Get("items")
	if items.Truthy() {
		n := items.Length()
		for i := 0; i < n; i++ {
			item := items.Index(i)
			if item.Get("kind").String() != "file" {
				continue
			}
			itemType := item.Get("type").String()
			if itemType != "" && !strings.HasPrefix(itemType, "image/") {
				continue
			}
			file := item.Call("getAsFile")
			if !file.Truthy() {
				continue
			}
			ft := file.Get("type").String()
			if ft == "" {
				ft = itemType
			}
			if ft == "" || strings.HasPrefix(ft, "image/") {
				return file, ft
			}
		}
	}

	files := cd.Get("files")
	if files.Truthy() {
		n := files.Length()
		for i := 0; i < n; i++ {
			file := files.Index(i)
			ft := file.Get("type").String()
			if strings.HasPrefix(ft, "image/") {
				return file, ft
			}
		}
	}

	return nil, ""
}

// HandlePaste registers a callback for this clipboard when a matching paste event occurs.
func (c *Clipboard) HandlePaste(ctx app.Context, prefix string, handler func(pasteData *PasteData)) {
	ctx.Handle("Clipboard:paste", func(context app.Context, action app.Action) {
		if data, ok := action.Value.(*PasteData); ok {
			if action.Tags.Get("id") != c.ID {
				return
			}
			if strings.HasPrefix(data.Type, prefix) {
				handler(data)
			}
		}
	})
}
