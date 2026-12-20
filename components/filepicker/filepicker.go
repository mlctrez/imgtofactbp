package filepicker

import (
	"errors"
	"fmt"

	"github.com/maxence-charriere/go-app/v10/pkg/app"
	"github.com/mlctrez/imgtofactbp/components"
)

// FilePicker hides an input of type file and dispatches actions on selection.
type FilePicker struct {
	app.Compo
	ID       string
	Multiple bool
	accept   string
}

type Response struct {
	Name string
	Size int
	Type string
	Data string
}

// Accept sets the accept attribute.
func (p *FilePicker) Accept(types string) *FilePicker {
	p.accept = types
	return p
}

// Open triggers the choose file dialog.
func (p *FilePicker) Open() {
	app.Window().GetElementByID(p.ID).Call("click")
}

// ReadFile asynchronously reads a JS File as a data URL without blocking the UI loop.
func ReadFile(file app.Value, onDone func(*Response, error)) {
	reader := app.Window().Get("FileReader").New()
	var onLoadEnd app.Func
	onLoadEnd = app.FuncOf(func(this app.Value, args []app.Value) interface{} {
		defer onLoadEnd.Release()
		if reader.Get("error").Truthy() {
			onDone(nil, errors.New("error reading file"))
			return nil
		}
		onDone(&Response{
			Name: file.Get("name").String(),
			Size: file.Get("size").Int(),
			Type: file.Get("type").String(),
			Data: reader.Get("result").String(),
		}, nil)
		return nil
	})
	reader.Set("onloadend", onLoadEnd)
	reader.Call("readAsDataURL", file)
}

func (p *FilePicker) onChange(ctx app.Context, e app.Event) {
	list, ok := components.ValueHelper{Root: e}.List("target", "files")
	if !ok {
		return
	}
	for _, fileValue := range list {
		ReadFile(fileValue, func(resp *Response, err error) {
			if err != nil {
				fmt.Println("onChange got error", err)
				return
			}
			ctx.NewActionWithValue("FilePicker:file", resp, app.Tag{Name: "id", Value: p.ID})
		})
	}
	// Reset so picking the same file again still triggers change.
	e.Get("target").Set("value", "")
}

// Handle registers the function callback for this file picker.
func (p *FilePicker) Handle(ctx app.Context, handler func(file *Response)) {
	ctx.Handle("FilePicker:file", func(context app.Context, action app.Action) {
		if response, ok := action.Value.(*Response); ok && action.Tags.Get("id") == p.ID {
			handler(response)
		}
	})
}

func (p *FilePicker) Render() app.UI {
	if p.ID == "" {
		panic("filePicker must have an ID attribute")
	}
	fileInput := app.Input().Type("file").ID(p.ID)
	fileInput.Style("display", "none").Multiple(p.Multiple)
	if p.accept != "" {
		fileInput.Accept(p.accept)
	}
	fileInput.OnChange(p.onChange)
	return fileInput
}
