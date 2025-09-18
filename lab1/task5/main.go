package main

import (
	"fmt"
	"image"
	"image/color"
	"image/draw"
	"image/jpeg"
	"math/rand"
	"os"
	"strconv"
	"strings"
	"time"

	"golang.org/x/image/font"
	"golang.org/x/image/font/basicfont"
	"golang.org/x/image/math/fixed"
)

const (
	width  = 720
	height = 360
)

func generateRandomString(length int) string {
	if length < 4 {
		return "Ошибка! Длина должна быть минимум 4 символа."
	}

	const (
		digits    = "0123456789"
		uppercase = "ABCDEFGHIJKLMNOPQRSTUVWXYZ"
		lowercase = "abcdefghijklmnopqrstuvwxyz"
		special   = "!#%:,.;*()[]{}<?@&-=+"
		allChars  = digits + uppercase + lowercase + special
	)

	rand.Seed(time.Now().UnixNano())

	required := []rune{
		rune(digits[rand.Intn(len(digits))]),
		rune(uppercase[rand.Intn(len(uppercase))]),
		rune(lowercase[rand.Intn(len(lowercase))]),
		rune(special[rand.Intn(len(special))]),
	}

	remaining := make([]rune, length-4)
	for i := 0; i < length-4; i++ {
		remaining[i] = rune(allChars[rand.Intn(len(allChars))])
	}

	result := append(required, remaining...)

	for i := len(result) - 1; i > 0; i-- {
		j := rand.Intn(i + 1)
		result[i], result[j] = result[j], result[i]
	}

	return string(result)
}

func createImageWithText(text string) error {
	img := image.NewRGBA(image.Rect(0, 0, width, height))

	draw.Draw(img, img.Bounds(), &image.Uniform{color.RGBA{0, 0, 0, 255}}, image.Point{}, draw.Src)

	for i := 0; i < 100000; i++ {
		x := rand.Intn(width)
		y := rand.Intn(height)
		greenValue := uint8(rand.Intn(106) + 150)
		img.Set(x, y, color.RGBA{0, greenValue, 0, 255})
	}

	for x := 0; x < width; x++ {
		y := height - (x * height / width)
		if y >= 0 && y < height {
			img.Set(x, y, color.RGBA{255, 255, 0, 255})
		}
	}

	fontSize := calculateFontSize(text)
	if fontSize < 4 || fontSize > 24 {
		return fmt.Errorf("Ошибка! Текст не помещается в изображение. Уменьшите длину строки.")
	}

	textWidth := len(text) * (fontSize / 2)
	textHeight := fontSize

	if textWidth > width || textHeight > height {
		return fmt.Errorf("Ошибка! Текст не помещается в изображение. Уменьшите длину строки.")
	}

	startX := (width - textWidth) / 2
	startY := (height + textHeight) / 2

	drawText(img, text, startX, startY, color.RGBA{255, 0, 0, 255})

	file, err := os.Create("output.jpg")
	if err != nil {
		return fmt.Errorf("Ошибка создания файла: %v", err)
	}
	defer file.Close()

	return jpeg.Encode(file, img, &jpeg.Options{Quality: 90})
}

func calculateFontSize(text string) int {
	maxSize := 24
	minSize := 4

	for size := maxSize; size >= minSize; size -= 2 {
		textWidth := len(text) * (size / 2)
		if textWidth <= width-20 {
			return size
		}
	}
	return minSize
}

func drawText(img *image.RGBA, text string, x, y int, col color.RGBA) {
	face := basicfont.Face7x13
	drawer := &font.Drawer{
		Dst:  img,
		Src:  &image.Uniform{col},
		Face: face,
		Dot:  fixed.Point26_6{fixed.Int26_6(x * 64), fixed.Int26_6(y * 64)},
	}
	drawer.DrawString(text)
}

func main() {
	var input string
	fmt.Print("Введите длину строки: ")
	fmt.Scanln(&input)

	length, err := strconv.Atoi(strings.TrimSpace(input))
	if err != nil {
		fmt.Println("Ошибка! Длина должна быть целым числом.")
		return
	}

	if length < 4 {
		fmt.Println("Ошибка! Длина должна быть минимум 4 символа.")
		return
	}

	text := generateRandomString(length)
	if strings.HasPrefix(text, "Ошибка!") {
		fmt.Println(text)
		return
	}

	err = createImageWithText(text)
	if err != nil {
		fmt.Println(err)
		return
	}

	fmt.Printf("Изображение создано с текстом: %s\n", text)
}
