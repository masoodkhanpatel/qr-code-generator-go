package main

import (
	"log"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/app"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/widget"
	"github.com/skip2/go-qrcode"
)

func main() {
	myApp := app.New()
	myWindow := myApp.NewWindow("QR Code Generator")

	input := widget.NewEntry()
	input.SetPlaceHolder("Enter data to encode")

	var pngBytes []byte

	img := canvas.NewImageFromResource(nil)
	img.FillMode = canvas.ImageFillContain
	img.SetMinSize(fyne.NewSize(256, 256))
	img.Hide()

	saveButton := widget.NewButton("Save QR Code", func() {
		if pngBytes == nil {
			dialog.ShowInformation("Error", "Generate a QR code first", myWindow)
			return
		}
		dialog.ShowFileSave(func(f fyne.URIWriteCloser, err error) {
			if err != nil || f == nil {
				return
			}
			defer f.Close()
			if _, err := f.Write(pngBytes); err != nil {
				log.Printf("Failed to save QR code: %v", err)
				dialog.ShowInformation("Error", "Failed to save file", myWindow)
				return
			}
		}, myWindow)
	})
	saveButton.Hide()

	generateButton := widget.NewButton("Generate QR Code", func() {
		data := input.Text
		if data == "" {
			dialog.ShowInformation("Error", "Please enter data to encode", myWindow)
			return
		}

		go func() {
			pngData, err := qrcode.Encode(data, qrcode.Medium, 256)
			if err != nil {
				log.Printf("Failed to generate QR code: %v", err)
				dialog.ShowInformation("Error", "Failed to generate QR code", myWindow)
				return
			}

			pngBytes = pngData
			resource := fyne.NewStaticResource("qrcode.png", pngData)
			img.Resource = resource
			img.Show()
			saveButton.Show()
			canvas.Refresh(img)
		}()
	})

	content := container.NewVBox(
		widget.NewLabel("QR Code Generator"),
		input,
		generateButton,
		saveButton,
		img,
	)
	myWindow.SetContent(content)
	myWindow.Resize(fyne.NewSize(300, 400))
	myWindow.ShowAndRun()
}
