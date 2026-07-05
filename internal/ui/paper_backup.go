package ui

import (
	"errors"
	"fmt"
	"image"
	"os/exec"
	"runtime"
	"strconv"
	"strings"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"

	"github.com/ThalesMMS/PGP-Client-go/internal/model"
)

const (
	paperBackupQRLimit       = 2048
	paperBackupFilePrefix    = "paper-backup-"
	paperBackupFileExtension = ".txt"
)

var errPaperBackupPrintUnavailable = errors.New("paper backup print unavailable")

type paperBackupBundle struct {
	Info        model.KeyInfo
	ArmoredKey  string
	QRImage     image.Image
	GeneratedAt time.Time
}

func (d *Desktop) paperBackupData(info model.KeyInfo) (paperBackupBundle, error) {
	if !info.IsPrivate {
		return paperBackupBundle{}, errors.New(d.tr(textKeydetailsUnavailable))
	}
	data, err := d.service.ExportPrivate(info.Fingerprint)
	if err != nil {
		return paperBackupBundle{}, err
	}
	armored := string(data)
	var qrImage image.Image
	if len([]byte(armored)) < paperBackupQRLimit {
		qrImage, err = qrCodeImage(armored, 300)
		if err != nil {
			return paperBackupBundle{}, err
		}
	}
	return paperBackupBundle{
		Info:        info,
		ArmoredKey:  armored,
		QRImage:     qrImage,
		GeneratedAt: time.Now(),
	}, nil
}

func (d *Desktop) showPaperBackup(info model.KeyInfo) {
	bundle, err := d.paperBackupData(info)
	if err != nil {
		dialog.ShowError(err, d.window)
		return
	}
	d.showPaperBackupDialog(bundle)
}

func (d *Desktop) showPaperBackupDialog(bundle paperBackupBundle) {
	armoredEntry := widget.NewMultiLineEntry()
	armoredEntry.SetText(bundle.ArmoredKey)
	armoredEntry.Wrapping = fyne.TextWrapOff
	armoredEntry.Disable()
	armoredScroll := container.NewVScroll(armoredEntry)
	armoredScroll.SetMinSize(fyne.NewSize(560, 220))

	copyKey := widget.NewButtonWithIcon(d.tr(textKeydetailsCopy), theme.ContentCopyIcon(), func() {
		d.window.Clipboard().SetContent(bundle.ArmoredKey)
		d.setStatus(d.tr(textKeydetailsCopied))
	})
	printButton := widget.NewButtonWithIcon(d.tr(textPaperBackupPrint), theme.DocumentPrintIcon(), func() {
		d.runAsync(d.tr(textPaperBackupPrinting), func() error {
			err := printPaperBackupText(paperBackupPrintableText(bundle))
			if errors.Is(err, errPaperBackupPrintUnavailable) {
				return errors.New(d.tr(textPaperBackupPrintNoSys))
			}
			return err
		}, func() { d.setStatus(d.tr(textPaperBackupPrinted)) })
	})
	saveButton := widget.NewButtonWithIcon(d.tr(textPaperBackupSave), theme.DocumentSaveIcon(), func() {
		save := dialog.NewFileSave(func(writer fyne.URIWriteCloser, err error) {
			if err != nil {
				dialog.ShowError(err, d.window)
				return
			}
			if writer == nil {
				return
			}
			if err := writeURI(writer, []byte(paperBackupPrintableText(bundle)), 0o600); err != nil {
				dialog.ShowError(err, d.window)
				return
			}
			d.setStatus(d.tr(textPaperBackupSaved))
		}, d.window)
		save.SetFileName(paperBackupFileName(bundle.Info))
		save.Show()
	})

	content := container.NewVBox(
		widget.NewLabelWithStyle(bundle.Info.PrimaryIdentity(), fyne.TextAlignLeading, fyne.TextStyle{Bold: true}),
		labeledValue(d.tr(textKeydetailsKeyID), bundle.Info.KeyID),
		labeledValue(d.tr(textKeydetailsAlgorithm), paperBackupAlgorithmLabel(bundle.Info)),
		labeledValue(d.tr(textKeydetailsCreated), formatDate(bundle.Info.CreatedAt)),
		labeledValue(d.tr(textKeydetailsFingerprint), formatFingerprint(bundle.Info.Fingerprint)),
		muted(d.tr(textPaperBackupWarning)),
		container.NewHBox(copyKey, printButton, saveButton),
		section(d.tr(textPaperBackupPrivateKey), armoredScroll),
	)
	if bundle.QRImage != nil {
		qrImage := canvas.NewImageFromImage(bundle.QRImage)
		qrImage.FillMode = canvas.ImageFillContain
		qrImage.SetMinSize(fyne.NewSize(300, 300))
		content.Add(section(d.tr(textFingerprintQRTitle), container.NewCenter(qrImage)))
	} else {
		content.Add(muted(d.tr(textPaperBackupNoQR)))
	}
	content.Add(muted(fmt.Sprintf(d.tr(textPaperBackupGenerated), formatDate(bundle.GeneratedAt))))

	prompt := dialog.NewCustom(d.tr(textPaperBackupTitle), d.tr(textAboutClose), container.NewVScroll(content), d.window)
	prompt.Resize(fyne.NewSize(680, 760))
	prompt.Show()
}

func paperBackupPrintableText(bundle paperBackupBundle) string {
	var builder strings.Builder
	builder.WriteString("PGP Key Paper Backup\n\n")
	builder.WriteString("Identity: " + bundle.Info.PrimaryIdentity() + "\n")
	builder.WriteString("Key ID: " + bundle.Info.KeyID + "\n")
	builder.WriteString(fmt.Sprintf("Algorithm: %s %d\n", bundle.Info.Algorithm, bundle.Info.Bits))
	builder.WriteString("Created: " + formatDate(bundle.Info.CreatedAt) + "\n")
	builder.WriteString("Fingerprint: " + formatFingerprint(bundle.Info.Fingerprint) + "\n")
	builder.WriteString("Generated: " + formatDate(bundle.GeneratedAt) + "\n\n")
	builder.WriteString(bundle.ArmoredKey)
	if !strings.HasSuffix(bundle.ArmoredKey, "\n") {
		builder.WriteByte('\n')
	}
	return builder.String()
}

func paperBackupFileName(info model.KeyInfo) string {
	return paperBackupFilePrefix + info.ShortKeyID + paperBackupFileExtension
}

func paperBackupAlgorithmLabel(info model.KeyInfo) string {
	return info.Algorithm + " " + strconv.Itoa(info.Bits)
}

func printPaperBackupText(text string) error {
	name, args, ok := paperBackupPrintCommand()
	if !ok {
		return errPaperBackupPrintUnavailable
	}
	cmd := exec.Command(name, args...)
	cmd.Stdin = strings.NewReader(text)
	return cmd.Run()
}

func paperBackupPrintCommand() (string, []string, bool) {
	switch runtime.GOOS {
	case "darwin", "linux":
		return "lp", []string{"-"}, true
	default:
		return "", nil, false
	}
}
