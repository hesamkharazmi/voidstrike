package render

import (
	"bytes"
	"fmt"

	"github.com/hajimehoshi/ebiten/v2/text/v2"
	"golang.org/x/image/font/gofont/gobold"
	"golang.org/x/image/font/gofont/goregular"
)

type faceKey struct {
	size int
	bold bool
}

// Fonts owns the embedded Go fonts and caches sized faces. No external font
// files are required, which keeps the WASM bundle self-contained.
type Fonts struct {
	boldSource    *text.GoTextFaceSource
	regularSource *text.GoTextFaceSource
	faces         map[faceKey]*text.GoTextFace
}

// NewFonts loads the embedded Go font family.
func NewFonts() (*Fonts, error) {
	bold, err := text.NewGoTextFaceSource(bytes.NewReader(gobold.TTF))
	if err != nil {
		return nil, fmt.Errorf("load bold font: %w", err)
	}
	regular, err := text.NewGoTextFaceSource(bytes.NewReader(goregular.TTF))
	if err != nil {
		return nil, fmt.Errorf("load regular font: %w", err)
	}
	return &Fonts{
		boldSource:    bold,
		regularSource: regular,
		faces:         make(map[faceKey]*text.GoTextFace),
	}, nil
}

// Face returns a cached face for the requested size.
func (f *Fonts) Face(size float64, bold bool) *text.GoTextFace {
	key := faceKey{size: int(size*2 + 0.5), bold: bold}
	if face, ok := f.faces[key]; ok {
		return face
	}
	source := f.regularSource
	if bold {
		source = f.boldSource
	}
	face := &text.GoTextFace{Source: source, Size: size}
	f.faces[key] = face
	return face
}
