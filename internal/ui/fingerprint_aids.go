package ui

import (
	"errors"
	"fmt"
	"image"
	"os/exec"
	"runtime"
	"strings"
	"sync"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/widget"
	"github.com/skip2/go-qrcode"
)

var errFingerprintSpeechUnavailable = errors.New("fingerprint speech unavailable")

type fingerprintSpeaker interface {
	Speak(text string) error
}

type commandFingerprintSpeaker struct {
	mu  sync.Mutex
	cmd *exec.Cmd
}

func newCommandFingerprintSpeaker() fingerprintSpeaker {
	return &commandFingerprintSpeaker{}
}

func (s *commandFingerprintSpeaker) Speak(text string) error {
	name, args, ok := fingerprintSpeechCommand(text)
	if !ok {
		return errFingerprintSpeechUnavailable
	}
	s.stop()
	cmd := exec.Command(name, args...)
	if err := cmd.Start(); err != nil {
		return err
	}
	s.mu.Lock()
	s.cmd = cmd
	s.mu.Unlock()
	go func() {
		_ = cmd.Wait()
		s.mu.Lock()
		if s.cmd == cmd {
			s.cmd = nil
		}
		s.mu.Unlock()
	}()
	return nil
}

func (s *commandFingerprintSpeaker) stop() {
	s.mu.Lock()
	cmd := s.cmd
	s.cmd = nil
	s.mu.Unlock()
	if cmd != nil && cmd.Process != nil {
		_ = cmd.Process.Kill()
	}
}

func fingerprintSpeechCommand(text string) (string, []string, bool) {
	switch runtime.GOOS {
	case "darwin":
		return "say", []string{text}, true
	case "linux":
		return "spd-say", []string{text}, true
	case "windows":
		script := "Add-Type -AssemblyName System.Speech; $s = New-Object System.Speech.Synthesis.SpeechSynthesizer; $s.Speak($args[0])"
		return "powershell", []string{"-NoProfile", "-Command", script, text}, true
	default:
		return "", nil, false
	}
}

func fingerprintPhoneticText(fingerprint string) string {
	words := make([]string, 0, len(fingerprint))
	for _, r := range normalizeFingerprintHex(fingerprint) {
		if word, ok := phoneticFingerprintWords[r]; ok {
			words = append(words, word)
		}
	}
	return strings.Join(words, " ")
}

func fingerprintQRCodeImage(fingerprint string, size int) (image.Image, error) {
	cleaned := strings.ToUpper(normalizeFingerprintHex(fingerprint))
	if cleaned == "" {
		return nil, errors.New("empty fingerprint")
	}
	return qrCodeImage(cleaned, size)
}

func qrCodeImage(content string, size int) (image.Image, error) {
	if size <= 0 {
		size = 200
	}
	code, err := qrcode.New(content, qrcode.Medium)
	if err != nil {
		return nil, err
	}
	return code.Image(size), nil
}

func normalizeFingerprintHex(fingerprint string) string {
	var cleaned strings.Builder
	for _, r := range strings.ToUpper(fingerprint) {
		if (r >= '0' && r <= '9') || (r >= 'A' && r <= 'F') {
			cleaned.WriteRune(r)
		}
	}
	return cleaned.String()
}

func (d *Desktop) showFingerprintQRCode(fingerprint string) {
	img, err := fingerprintQRCodeImage(fingerprint, 220)
	if err != nil {
		dialog.ShowError(err, d.window)
		return
	}
	qrImage := canvas.NewImageFromImage(img)
	qrImage.FillMode = canvas.ImageFillContain
	qrImage.SetMinSize(fyne.NewSize(220, 220))
	fingerprintLabel := widget.NewLabel(formatFingerprint(fingerprint))
	fingerprintLabel.Wrapping = fyne.TextWrapWord
	content := container.NewVBox(
		container.NewCenter(qrImage),
		muted(d.tr(textFingerprintQRHelp)),
		fingerprintLabel,
	)
	prompt := dialog.NewCustom(d.tr(textFingerprintQRTitle), d.tr(textAboutClose), content, d.window)
	prompt.Resize(fyne.NewSize(360, 420))
	prompt.Show()
}

func (d *Desktop) readFingerprintAloud(fingerprint string) {
	text := fingerprintPhoneticText(fingerprint)
	if text == "" {
		dialog.ShowError(errors.New(d.tr(textFingerprintReadInvalid)), d.window)
		return
	}
	if d.speaker == nil {
		dialog.ShowError(errors.New(d.tr(textFingerprintReadNoSystem)), d.window)
		return
	}
	if err := d.speaker.Speak(text); err != nil {
		if errors.Is(err, errFingerprintSpeechUnavailable) {
			err = errors.New(d.tr(textFingerprintReadNoSystem))
		}
		dialog.ShowError(err, d.window)
		d.setStatus(fmt.Sprintf(d.tr(textStatusFailed), errorText(err)))
		return
	}
	d.setStatus(d.tr(textFingerprintReadStarted))
}

var phoneticFingerprintWords = map[rune]string{
	'0': "Zero",
	'1': "One",
	'2': "Two",
	'3': "Three",
	'4': "Four",
	'5': "Five",
	'6': "Six",
	'7': "Seven",
	'8': "Eight",
	'9': "Nine",
	'A': "Alpha",
	'B': "Bravo",
	'C': "Charlie",
	'D': "Delta",
	'E': "Echo",
	'F': "Foxtrot",
}
