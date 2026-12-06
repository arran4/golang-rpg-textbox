package util

import (
	"errors"
	"fmt"

	"github.com/golang/freetype/truetype"
	"golang.org/x/image/font"
	"golang.org/x/image/font/gofont/goregular"
	"golang.org/x/image/font/opentype"
)

// GetOpenTypeFace creates a font.Face from an OpenType/TrueType font.
func GetOpenTypeFace(fontsize, dpi float64, f *opentype.Font) (font.Face, error) {
	return opentype.NewFace(f, &opentype.FaceOptions{
		Size:    fontsize,
		DPI:     dpi,
		Hinting: font.HintingFull,
	})
}

// OpenOpenTypeFont parses a named built-in font using golang.org/x/image/font/opentype.
func OpenOpenTypeFont(name string) (*opentype.Font, error) {
	b, err := FontByName(name)
	if err != nil {
		return nil, fmt.Errorf("font open error: %w", err)
	}
	f, err := opentype.Parse(b)
	if err != nil {
		return nil, fmt.Errorf("font load error: %w", err)
	}
	return f, nil
}

// GetFace returns a font.Face for the given built-in font name via opentype.
func GetFace(name string, fontsize, dpi float64) (font.Face, error) {
	f, err := OpenOpenTypeFont(name)
	if err != nil {
		return nil, err
	}
	return GetOpenTypeFace(fontsize, dpi, f)
}

// GetFontFace creates a font.Face from a *truetype.Font.
//
// Deprecated: Prefer GetOpenTypeFace with golang.org/x/image/font/opentype.
func GetFontFace(fontsize float64, dpi float64, gr *truetype.Font) font.Face {
	return truetype.NewFace(gr, &truetype.Options{
		Size: fontsize,
		DPI:  dpi,
	})
}

// OpenFont loads a TrueType font by name.
//
// Deprecated: Prefer OpenOpenTypeFont and golang.org/x/image/font/opentype.
func OpenFont(name string) (*truetype.Font, error) {
	b, err := FontByName(name)
	if err != nil {
		return nil, fmt.Errorf("font open error: %w", err)
	}
	gr, err := truetype.Parse(b)
	if err != nil {
		return nil, fmt.Errorf("font load error: %w", err)
	}
	return gr, nil
}

func FontByName(name string) ([]byte, error) {
	switch name {
	case "goregular":
		return goregular.TTF, nil
	}
	return nil, errors.New("font not found")
}
