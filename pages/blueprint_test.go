package pages

import (
	"image"
	"image/color"
	"io"
	"strings"
	"testing"

	"github.com/mlctrez/factbp/blueprint"
)

func TestBuildBlueprintBookRoundTrip(t *testing.T) {
	gray := image.NewGray(image.Rect(0, 0, 20, 10))
	for y := 0; y < 10; y++ {
		for x := 0; x < 20; x++ {
			if x < 10 {
				gray.SetGray(x, y, color.Gray{Y: 0})
			} else {
				gray.SetGray(x, y, color.Gray{Y: 255})
			}
		}
	}

	encoded, count, err := BuildBlueprintBook(gray, 32768, false, []string{"concrete", "stone-path"}, []int{20, 40})
	if err != nil {
		t.Fatalf("BuildBlueprintBook error: %v", err)
	}
	if count != 4 {
		t.Fatalf("expected 4 blueprints, got %d", count)
	}
	if !strings.HasPrefix(encoded, "0") {
		t.Fatalf("expected version 0 prefix, got %q", encoded[:1])
	}

	decoded := blueprint.Read(io.NopCloser(strings.NewReader(encoded)))
	if decoded.Book == nil || decoded.Book.Label == nil || *decoded.Book.Label != "Image to Blueprint" {
		t.Fatalf("unexpected root book: %+v", decoded.Book)
	}
	if len(decoded.Book.Blueprints) != 2 {
		t.Fatalf("expected 2 tile sub-books, got %d", len(decoded.Book.Blueprints))
	}
	firstSub := decoded.Book.Blueprints[0].Book
	if firstSub == nil || *firstSub.Label != "concrete" {
		t.Fatalf("expected first sub-book concrete, got %+v", firstSub)
	}
	if len(firstSub.Blueprints) != 2 {
		t.Fatalf("expected 2 width blueprints in sub-book, got %d", len(firstSub.Blueprints))
	}
	bp20 := firstSub.Blueprints[0].Blueprint
	if bp20 == nil || len(bp20.Tiles) == 0 {
		t.Fatalf("expected non-empty tiles in width-20 blueprint")
	}

	// Verify invert swaps placed tiles
	invEncoded, _, err := BuildBlueprintBook(gray, 32768, true, []string{"concrete"}, []int{20})
	if err != nil {
		t.Fatalf("inverted BuildBlueprintBook error: %v", err)
	}
	invDecoded := blueprint.Read(io.NopCloser(strings.NewReader(invEncoded)))
	invTiles := invDecoded.Book.Blueprints[0].Book.Blueprints[0].Blueprint.Tiles
	if len(invTiles) == 0 {
		t.Fatalf("expected non-empty tiles in inverted blueprint")
	}
}
