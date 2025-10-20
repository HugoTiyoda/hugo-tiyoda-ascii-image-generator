package converter

import (
	"errors"
	"image"
	"image/color"
	"strings"
)

type ConverterService struct {
}

func (s *ConverterService) Convert(img image.Image, opts ConversionOptions) (string, error) {
	if img == nil {
		return "", errors.New("image cannot be nil")
	}

	if opts.Width <= 0 {
		return "", errors.New("width must be greater than 0")
	}

	charset := GetCharSet(opts.CharSet)
	if len(charset) == 0 {
		return "", errors.New("charset cannot be empty")
	}

	bounds := img.Bounds()
	var result strings.Builder

	for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
		for x := bounds.Min.X; x < bounds.Max.X; x++ {
			brightness := s.calculateBrightness(img.At(x, y))
			char := s.mapBrightnessToChar(brightness, charset)
			result.WriteRune(char)
		}
		result.WriteRune('\n')
	}

	return result.String(), nil
}

func (s *ConverterService) calculateBrightness(c color.Color) float64 {
	r, g, b, _ := c.RGBA()


	r8 := float64(r >> 8)
	g8 := float64(g >> 8)
	b8 := float64(b >> 8)

	// Calculate perceived brightness using standard formula
	return 0.299*r8 + 0.587*g8 + 0.114*b8
}

func (s *ConverterService) mapBrightnessToChar(brightness float64, charset string) rune {
	// Normalize brightness (0-255) to charset index
	charsetRunes := []rune(charset)
	index := int((brightness / 255.0) * float64(len(charsetRunes)-1))

	if index < 0 {
		index = 0
	}
	if index >= len(charsetRunes) {
		index = len(charsetRunes) - 1
	}

	return charsetRunes[index]
}
