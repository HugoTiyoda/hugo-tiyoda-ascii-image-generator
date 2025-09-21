package image

import (
	"bytes"
	"encoding/base64"
	"errors"
	"image"

	"golang.org/x/image/draw"
)

type LoaderService struct {
}

func (s *LoaderService) Load(imgBase64 string) (image.Image, error) {
	if imgBase64 == "" {
		return nil, errors.New("base64 string is empty") //todo maybe this is a input(controller, cli, etc) validation.
	}

	data, err := base64.StdEncoding.DecodeString(imgBase64)
	if err != nil {
		return nil, errors.New("invalid base64 encoding: " + err.Error())
	}

	img, _, err := image.Decode(bytes.NewReader(data))
	if err != nil {
		return nil, errors.New("failed to decode image: " + err.Error())
	}
	//todo the value of resize need to be calculated or passed by user, need to think about it
	return s.resize(img, 80), nil
}


func (s *LoaderService) resize(img image.Image, width int) image.Image {
	bounds := img.Bounds()
	height := (bounds.Dy() * width * 2) / (bounds.Dx() * 3)
	if height <= 0 {
		height = 1
	}

	newImage := image.NewRGBA(image.Rect(0, 0, width, height))
	draw.CatmullRom.Scale(newImage, newImage.Bounds(), img, bounds, draw.Over, nil)
	return newImage
}
