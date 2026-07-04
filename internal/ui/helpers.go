package ui

import (
	"bytes"
	"errors"
	"fmt"
	"image/color"
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"

	"github.com/ThalesMMS/PGP-Client-go/internal/model"
)

func heading(text string) *widget.Label {
	label := widget.NewLabel(text)
	label.TextStyle = fyne.TextStyle{Bold: true}
	label.Importance = widget.HighImportance
	return label
}

func muted(text string) *widget.Label {
	label := widget.NewLabel(text)
	label.Importance = widget.LowImportance
	return label
}

// subtleText is a fixed mid-gray label that stays legible whether it sits on
// the plain background or a tinted selection/hover highlight, unlike muted()
// whose placeholder color can wash out against a colored backdrop.
func subtleText(text string) *canvas.Text {
	label := canvas.NewText(text, color.NRGBA{R: 176, G: 176, B: 184, A: 255})
	label.TextSize = 13
	return label
}

func section(title string, objects ...fyne.CanvasObject) fyne.CanvasObject {
	label := canvas.NewText(strings.ToUpper(title), theme.Color(theme.ColorNamePlaceHolder))
	label.TextStyle = fyne.TextStyle{Bold: true}
	label.TextSize = 12
	items := []fyne.CanvasObject{label, spacer(1, 2)}
	items = append(items, objects...)
	return container.NewVBox(items...)
}

func card(objects ...fyne.CanvasObject) fyne.CanvasObject {
	background := canvas.NewRectangle(color.NRGBA{R: 31, G: 31, B: 36, A: 255})
	background.CornerRadius = 12
	background.StrokeColor = color.NRGBA{R: 255, G: 255, B: 255, A: 20}
	background.StrokeWidth = 1
	return container.NewStack(background, container.NewPadded(container.NewVBox(objects...)))
}

// pageHeader renders the large title + muted subtitle used at the top of each page.
func pageHeader(title, subtitle string) fyne.CanvasObject {
	titleText := canvas.NewText(title, theme.Color(theme.ColorNameForeground))
	titleText.TextSize = 26
	titleText.TextStyle = fyne.TextStyle{Bold: true}
	subtitleText := canvas.NewText(subtitle, theme.Color(theme.ColorNamePlaceHolder))
	subtitleText.TextSize = 13
	return container.NewPadded(container.NewVBox(titleText, subtitleText, spacer(1, 2)))
}

var monogramPalette = []color.NRGBA{
	{R: 255, G: 149, B: 48, A: 255},
	{R: 88, G: 166, B: 255, A: 255},
	{R: 82, G: 199, B: 132, A: 255},
	{R: 163, G: 113, B: 247, A: 255},
	{R: 236, G: 105, B: 105, A: 255},
	{R: 57, G: 197, B: 187, A: 255},
	{R: 232, G: 140, B: 200, A: 255},
}

func accentFor(seed string) color.NRGBA {
	sum := 0
	for _, r := range seed {
		sum += int(r)
	}
	if sum < 0 {
		sum = -sum
	}
	return monogramPalette[sum%len(monogramPalette)]
}

func initialsOf(name string) string {
	fields := strings.Fields(strings.TrimSpace(name))
	initials := ""
	for i, field := range fields {
		if i >= 2 {
			break
		}
		runes := []rune(field)
		initials += strings.ToUpper(string(runes[0]))
	}
	if initials == "" {
		initials = "?"
	}
	return initials
}

// monogram builds a colored circular avatar with the key owner's initials.
// It returns the canvas object plus the circle and text so list rows can
// restyle them in place.
func monogram(size float32) (fyne.CanvasObject, *canvas.Rectangle, *canvas.Text) {
	circle := canvas.NewRectangle(color.NRGBA{R: 255, G: 149, B: 48, A: 45})
	circle.CornerRadius = size / 2
	text := canvas.NewText("", color.NRGBA{R: 255, G: 149, B: 48, A: 255})
	text.TextSize = size * 0.38
	text.TextStyle = fyne.TextStyle{Bold: true}
	text.Alignment = fyne.TextAlignCenter
	avatar := container.NewStack(spacer(size, size), circle, container.NewCenter(text))
	return avatar, circle, text
}

func styleMonogram(circle *canvas.Rectangle, text *canvas.Text, name, seed string) {
	accent := accentFor(seed)
	circle.FillColor = color.NRGBA{R: accent.R, G: accent.G, B: accent.B, A: 42}
	circle.StrokeColor = color.NRGBA{R: accent.R, G: accent.G, B: accent.B, A: 120}
	circle.StrokeWidth = 1
	circle.Refresh()
	text.Color = accent
	text.Text = initialsOf(name)
	text.Refresh()
}

func labeledValue(label, value string) fyne.CanvasObject {
	left := muted(label)
	right := widget.NewLabel(value)
	right.Wrapping = fyne.TextWrapWord
	return container.NewBorder(nil, nil, left, nil, right)
}

func formatFingerprint(fingerprint string) string {
	fingerprint = strings.ReplaceAll(strings.ToUpper(fingerprint), " ", "")
	parts := make([]string, 0, (len(fingerprint)+3)/4)
	for len(fingerprint) > 0 {
		n := 4
		if len(fingerprint) < n {
			n = len(fingerprint)
		}
		parts = append(parts, fingerprint[:n])
		fingerprint = fingerprint[n:]
	}
	return strings.Join(parts, " ")
}

func formatDate(value time.Time) string {
	if value.IsZero() {
		return "N/A"
	}
	return value.Local().Format("02 Jan 2006")
}

func keyKind(language string, info model.KeyInfo) string {
	if info.IsPrivate {
		if info.IsLocked {
			return localize(language, textKeydetailsProtected)
		}
		return localize(language, textKeydetailsSecret)
	}
	return localize(language, textKeydetailsPublic)
}

func trustLabel(language string, level model.TrustLevel) string {
	switch level {
	case model.TrustNever:
		return localize(language, textTrustNever)
	case model.TrustMarginal:
		return localize(language, textTrustMarginal)
	case model.TrustFull:
		return localize(language, textTrustFull)
	case model.TrustUltimate:
		return localize(language, textTrustUltimate)
	default:
		return localize(language, textTrustUnknown)
	}
}

func trustFromLabel(language, value string) model.TrustLevel {
	switch value {
	case localize(language, textTrustNever), localize("en", textTrustNever):
		return model.TrustNever
	case localize(language, textTrustMarginal), localize("en", textTrustMarginal):
		return model.TrustMarginal
	case localize(language, textTrustFull), localize("en", textTrustFull):
		return model.TrustFull
	case localize(language, textTrustUltimate), localize("en", textTrustUltimate):
		return model.TrustUltimate
	default:
		return model.TrustUnknown
	}
}

func extensionForEncrypted(armor bool) string {
	if armor {
		return ".asc"
	}
	return ".gpg"
}

func suggestedDecryptedPath(path string) string {
	lower := strings.ToLower(path)
	for _, ext := range []string{".gpg", ".pgp", ".asc"} {
		if strings.HasSuffix(lower, ext) {
			return path[:len(path)-len(ext)]
		}
	}
	return path + ".decrypted"
}

func writeURI(writer fyne.URIWriteCloser, data []byte, mode os.FileMode) error {
	if writer == nil {
		return errors.New("invalid destination")
	}
	uri := writer.URI()
	_, writeErr := io.Copy(writer, bytes.NewReader(data))
	closeErr := writer.Close()
	if writeErr != nil {
		return writeErr
	}
	if closeErr != nil {
		return closeErr
	}
	if uri != nil && uri.Scheme() == "file" && strings.TrimSpace(uri.Path()) != "" {
		if err := os.Chmod(uri.Path(), mode); err != nil {
			return err
		}
	}
	return nil
}

func filePickerRow(window fyne.Window, entry *widget.Entry, save bool, suggested, buttonLabel string) fyne.CanvasObject {
	button := widget.NewButtonWithIcon(buttonLabel, theme.FolderOpenIcon(), func() {
		if save {
			// A FileSave dialog creates/truncates the selected file before the
			// cryptographic operation starts. Select the directory instead and let
			// the transactional writer create the final file only on success.
			dialog.NewFolderOpen(func(folder fyne.ListableURI, err error) {
				if err != nil {
					dialog.ShowError(err, window)
					return
				}
				if folder == nil {
					return
				}
				name := suggested
				if current := strings.TrimSpace(entry.Text); current != "" {
					base := filepath.Base(current)
					if base != "." && base != string(filepath.Separator) {
						name = base
					}
				}
				if name == "" {
					name = "output.bin"
				}
				entry.SetText(filepath.Join(folder.Path(), name))
			}, window).Show()
			return
		}
		dialog.NewFileOpen(func(reader fyne.URIReadCloser, err error) {
			if err != nil {
				dialog.ShowError(err, window)
				return
			}
			if reader == nil {
				return
			}
			entry.SetText(reader.URI().Path())
			_ = reader.Close()
		}, window).Show()
	})
	return container.NewBorder(nil, nil, nil, button, entry)
}

func spacer(width, height float32) fyne.CanvasObject {
	object := canvas.NewRectangle(color.Transparent)
	object.SetMinSize(fyne.NewSize(width, height))
	return object
}

func statusBadge(text string, ok bool) fyne.CanvasObject {
	icon := theme.WarningIcon()
	tint := color.NRGBA{R: 255, G: 180, B: 80, A: 255}
	if ok {
		icon = theme.ConfirmIcon()
		tint = color.NRGBA{R: 82, G: 199, B: 132, A: 255}
	}
	label := canvas.NewText(text, tint)
	label.TextStyle = fyne.TextStyle{Bold: true}
	label.TextSize = 13
	iconImage := canvas.NewImageFromResource(icon)
	iconImage.FillMode = canvas.ImageFillContain
	iconImage.SetMinSize(fyne.NewSize(16, 16))
	row := container.NewHBox(iconImage, label)
	background := canvas.NewRectangle(color.NRGBA{R: tint.R, G: tint.G, B: tint.B, A: 28})
	background.CornerRadius = 14
	return container.NewStack(background, container.NewPadded(row))
}

func errorText(err error) string {
	if err == nil {
		return ""
	}
	return fmt.Sprintf("%v", err)
}

func center(object fyne.CanvasObject) fyne.CanvasObject {
	return container.New(layout.NewCenterLayout(), object)
}
