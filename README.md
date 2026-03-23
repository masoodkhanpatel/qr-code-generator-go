# QR Code Generator

A simple desktop QR code generator built with Go and Fyne.

## Features

- Generate QR codes from any text or URL
- Save QR codes as PNG files

## Requirements

- Go 1.26+
- A C compiler (required by Fyne) — on Windows, install [TDM-GCC](https://jmeubank.github.io/tdm-gcc/)

## Installation

```bash
git clone https://github.com/masoodkhanpatel/qr-code-generator.git
cd qr-code-generator
go mod tidy
go run main.go
```

## Build

```bash
go build -o qr-code-generator .
```

## Usage

1. Enter text or a URL in the input field
2. Click **Generate QR Code**
3. Optionally click **Save QR Code** to save the image as a PNG

## Dependencies

- [Fyne](https://fyne.io/) — cross-platform GUI framework
- [go-qrcode](https://github.com/skip2/go-qrcode) — QR code generation
