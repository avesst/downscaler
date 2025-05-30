package main

import (
	"bytes"
	"fmt"
	"image"
	"image/jpeg"
	"image/png"
	"os"
	"os/exec"
	"strings"

	"github.com/disintegration/imaging"
	"golang.org/x/image/bmp"
)

func main() {
	// Read image data from clipboard using xclip
	clipData, err := readClipboardImage()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error reading clipboard image: %v\n", err)
		return
	}

	// Attempt to decode the clipboard content as an image
	img, format, err := decodeImage(clipData)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Clipboard content is not a valid image: %v\n", err)
		return
	}

	// Get original image dimensions and file size
	origWidth, origHeight := img.Bounds().Dx(), img.Bounds().Dy()
	origSize := len(clipData)

	// Output original image details
	fmt.Printf("Original Image:\n")
	fmt.Printf("  Format: %s\n", format)
	fmt.Printf("  Dimensions: %dx%d pixels\n", origWidth, origHeight)
	fmt.Printf("  File Size: %d bytes (%.2f KB)\n", origSize, float64(origSize)/1024)

	// Prompt for downscale percentage
	var percent float64
	fmt.Print("Enter the percentage to downscale the image (e.g., 50 for 50%): ")
	_, err = fmt.Scanf("%f", &percent)
	if err != nil || percent <= 0 || percent > 100 {
		fmt.Fprintf(os.Stderr, "Invalid percentage: must be between 0 and 100\n")
		return
	}

	// Calculate new dimensions
	newWidth := int(float64(origWidth) * (percent / 100))
	newHeight := int(float64(origHeight) * (percent / 100))
	if newWidth < 1 || newHeight < 1 {
		fmt.Fprintf(os.Stderr, "Resulting dimensions too small\n")
		return
	}

	// Downscale the image
	resizedImg := imaging.Resize(img, newWidth, newHeight, imaging.Lanczos)

	// Encode the resized image to a buffer
	var buf bytes.Buffer
	switch strings.ToLower(format) {
	case "png":
		err = png.Encode(&buf, resizedImg)
	case "jpeg", "jpg":
		err = jpeg.Encode(&buf, resizedImg, &jpeg.Options{Quality: 90})
	case "bmp":
		err = bmp.Encode(&buf, resizedImg)
	default:
		fmt.Fprintf(os.Stderr, "Unsupported image format for encoding: %s\n", format)
		return
	}
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error encoding resized image: %v\n", err)
		return
	}

	// Get new file size
	newSize := buf.Len()

	// Output new image details
	fmt.Printf("\nResized Image:\n")
	fmt.Printf("  Dimensions: %dx%d pixels\n", newWidth, newHeight)
	fmt.Printf("  File Size: %d bytes (%.2f KB)\n", newSize, float64(newSize)/1024)

	// Write the resized image back to the clipboard using xclip
	err = writeClipboardImage(buf.Bytes(), format)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error writing to clipboard: %v\n", err)
		return
	}
	fmt.Println("Resized image has been copied to the clipboard!")
}

// readClipboardImage uses xclip to read image data from the clipboard
func readClipboardImage() ([]byte, error) {
	// Check available targets
	targetsCmd := exec.Command("xclip", "-selection", "clipboard", "-t", "TARGETS", "-o")
	targetsOutput, err := targetsCmd.Output()
	if err != nil {
		return nil, fmt.Errorf("failed to check clipboard targets: %v", err)
	}

	targets := string(targetsOutput)
	// Prefer common image formats
	formats := []string{"image/png", "image/jpeg", "image/bmp"}
	selectedFormat := ""
	for _, f := range formats {
		if strings.Contains(targets, f) {
			selectedFormat = f
			break
		}
	}
	if selectedFormat == "" {
		return nil, fmt.Errorf("no supported image format found in clipboard")
	}

	// Read the image data
	cmd := exec.Command("xclip", "-selection", "clipboard", "-t", selectedFormat, "-o")
	data, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("failed to read image from clipboard: %v", err)
	}
	return data, nil
}

// decodeImage attempts to decode the clipboard content as an image
func decodeImage(data []byte) (image.Image, string, error) {
	reader := bytes.NewReader(data)
	img, format, err := image.Decode(reader)
	if err != nil {
		return nil, "", err
	}
	return img, format, nil
}

// writeClipboardImage writes the resized image back to the clipboard using xclip
func writeClipboardImage(data []byte, format string) error {
	// Map the Go image format to xclip-compatible MIME type
	mimeType := ""
	switch strings.ToLower(format) {
	case "png":
		mimeType = "image/png"
	case "jpeg", "jpg":
		mimeType = "image/jpeg"
	case "bmp":
		mimeType = "image/bmp"
	default:
		return fmt.Errorf("unsupported format for clipboard: %s", format)
	}

	cmd := exec.Command("xclip", "-selection", "clipboard", "-t", mimeType)
	cmd.Stdin = bytes.NewReader(data)
	err := cmd.Run()
	if err != nil {
		return fmt.Errorf("failed to write image to clipboard: %v", err)
	}
	return nil
}
