package main

import (
	"fmt"
	"image"
	_ "image/jpeg"
	_ "image/png"
	"os"

	"hugo-tiyoda-ascii-image-generator/domain/converter"

	"golang.org/x/image/draw"
)

func main() {
	imagePath := "test.jpg"

	file, err := os.Open(imagePath)
	if err != nil {
		fmt.Printf("Erro ao abrir imagem: %v\n", err)
		fmt.Println("Coloque uma imagem chamada 'test.png' na raiz do projeto")
		return
	}
	defer file.Close()

	img, _, err := image.Decode(file)
	if err != nil {
		fmt.Printf("Erro ao decodificar imagem: %v\n", err)
		return
	}

	resizedImg := resize(img, 80)

	converterService := &converter.ConverterService{}
	opts := converter.ConversionOptions{
		Width:   80,
		CharSet: "standard",
	}

	ascii, err := converterService.Convert(resizedImg, opts)
	if err != nil {
		fmt.Printf("Erro ao converter para ASCII: %v\n", err)
		return
	}

	fmt.Println(ascii)
}

func resize(img image.Image, width int) image.Image {
	bounds := img.Bounds()
	height := (bounds.Dy() * width * 2) / (bounds.Dx() * 3)
	if height <= 0 {
		height = 1
	}

	newImage := image.NewRGBA(image.Rect(0, 0, width, height))
	draw.CatmullRom.Scale(newImage, newImage.Bounds(), img, bounds, draw.Over, nil)
	return newImage
}
