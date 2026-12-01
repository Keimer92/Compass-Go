//go:build !windows

package clipboard

import "fmt"

// Write no hace nada fuera de Windows.
func Write(text string) error {
	return fmt.Errorf("el portapapeles solo esta implementado en Windows")
}

// WriteImagePNG no hace nada fuera de Windows.
func WriteImagePNG(data []byte) error {
	return fmt.Errorf("el portapapeles solo esta implementado en Windows")
}
