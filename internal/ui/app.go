package ui

import (
	"context"
	"embed"
	"errors"
	"image/color"
	"io"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"fyne.io/fyne/v2"
	fyneapp "fyne.io/fyne/v2/app"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"

	"github.com/ThalesMMS/PGP-Client-go/internal/model"
	pgpcore "github.com/ThalesMMS/PGP-Client-go/internal/pgp"
)

//go:embed icon.png
var embeddedAssets embed.FS

type pageID string

const (
	pageKeyring pageID = "keyring"
	pageEncrypt pageID = "encrypt"
	pageDecrypt pageID = "decrypt"
	pageSign    pageID = "sign"
	pageVerify  pageID = "verify"
)

// Desktop is the main Fyne controller. It owns view state only; key and crypto
// operations remain in the service package.
type Desktop struct {
	app     fyne.App
	window  fyne.Window
	service *pgpcore.Service

	content *fyne.Container
	status  *widget.Label
	reveal  *widget.Button
	page    pageID

	keys         []model.KeyInfo
	pendingFile  string
	revealPath   string
	workflow     workflowSessionState
	activeMu     sync.Mutex
	activeCancel context.CancelFunc

	navButtons map[pageID]*widget.Button
}

func New(service *pgpcore.Service) (*Desktop, error) {
	if service == nil {
		return nil, errors.New("nil OpenPGP service")
	}
	application := fyneapp.NewWithID("com.thalesmms.pgpclientgo")
	application.Settings().SetTheme(MacPGPTheme{})
	if iconBytes, err := embeddedAssets.ReadFile("icon.png"); err == nil {
		application.SetIcon(fyne.NewStaticResource("pgp-client.png", iconBytes))
	}
	window := application.NewWindow("PGP Client")
	window.Resize(fyne.NewSize(1280, 800))
	window.SetMaster()

	desktop := &Desktop{
		app:        application,
		window:     window,
		service:    service,
		content:    container.NewMax(),
		status:     widget.NewLabel("Ready"),
		workflow:   newWorkflowSessionState(service.Settings()),
		navButtons: make(map[pageID]*widget.Button),
	}
	if err := desktop.reloadKeys(); err != nil {
		return nil, err
	}
	desktop.installLifecycleLocks()
	desktop.buildWindow()
	desktop.showBackupReminder()
	return desktop, nil
}

func (d *Desktop) showBackupReminder() {
	decision := backupReminderDecisionFor(d.service.Settings(), time.Now())
	if decision.Status == "" {
		return
	}
	d.setStatus(decision.Status)
	if decision.Notification != nil {
		d.app.SendNotification(decision.Notification)
	}
}

type backupReminderDecision struct {
	Status       string
	Notification *fyne.Notification
}

func backupReminderDecisionFor(settings model.Settings, now time.Time) backupReminderDecision {
	if !settings.BackupReminderEnabled || settings.BackupReminderDays <= 0 {
		return backupReminderDecision{}
	}
	if settings.LastBackupAt == nil {
		return backupReminderDecision{
			Status: "Backup recommended: no backup recorded",
			Notification: &fyne.Notification{
				Title:   "Backup recommended",
				Content: "No backup has been recorded. Create an encrypted backup to help protect access to your keys.",
			},
		}
	}
	dueAt := settings.LastBackupAt.Add(time.Duration(settings.BackupReminderDays) * 24 * time.Hour)
	if now.Before(dueAt) {
		return backupReminderDecision{}
	}
	lastBackup := settings.LastBackupAt.Local().Format("2006-01-02")
	return backupReminderDecision{
		Status: "Backup recommended: last backup on " + lastBackup,
		Notification: &fyne.Notification{
			Title:   "Backup recommended",
			Content: "Your last backup was on " + lastBackup + ". Create a new encrypted backup to keep recovery current.",
		},
	}
}

func Run(service *pgpcore.Service, initialPaths ...string) error {
	desktop, err := New(service)
	if err != nil {
		return err
	}
	for _, path := range initialPaths {
		if strings.TrimSpace(path) != "" {
			desktop.openPath(path)
			break
		}
	}
	desktop.window.ShowAndRun()
	return nil
}

func (d *Desktop) buildWindow() {
	sidebar := d.buildSidebar()
	separator := canvas.NewRectangle(theme.Color(theme.ColorNameSeparator))
	separator.SetMinSize(fyne.NewSize(1, 1))
	left := container.NewBorder(nil, nil, nil, separator, sidebar)
	left.Resize(fyne.NewSize(224, 800))

	dot := canvas.NewRectangle(accentColor)
	dot.CornerRadius = 4
	dot.SetMinSize(fyne.NewSize(8, 8))
	d.reveal = widget.NewButtonWithIcon("Reveal", theme.FolderOpenIcon(), func() {
		if err := revealPath(d.revealPath); err != nil {
			dialog.ShowError(err, d.window)
		}
	})
	d.reveal.Disable()
	statusRow := container.NewBorder(nil, nil, nil, d.reveal, container.NewHBox(container.NewCenter(dot), d.status))
	statusBar := container.NewStack(
		canvas.NewRectangle(theme.Color(theme.ColorNameHeaderBackground)),
		container.NewBorder(canvas.NewRectangle(theme.Color(theme.ColorNameSeparator)), nil, nil, nil,
			container.NewPadded(statusRow)),
	)
	root := container.NewBorder(nil, statusBar, left, nil, container.NewPadded(d.content))
	d.window.SetContent(root)
	d.window.SetMainMenu(d.mainMenu())
	d.window.SetOnDropped(d.handleDrop)
	d.showPage(pageKeyring)
}

func sidebarSectionLabel(text string) fyne.CanvasObject {
	label := canvas.NewText(text, theme.Color(theme.ColorNamePlaceHolder))
	label.TextStyle = fyne.TextStyle{Bold: true}
	label.TextSize = 11
	return container.NewPadded(label)
}

func (d *Desktop) buildSidebar() fyne.CanvasObject {
	logoBytes, _ := embeddedAssets.ReadFile("icon.png")
	logo := canvas.NewImageFromResource(fyne.NewStaticResource("logo.png", logoBytes))
	logo.SetMinSize(fyne.NewSize(36, 36))
	logo.FillMode = canvas.ImageFillContain
	logoBackground := canvas.NewRectangle(color.NRGBA{R: 255, G: 149, B: 48, A: 30})
	logoBackground.CornerRadius = 10
	logoBadge := container.NewStack(logoBackground, spacer(48, 48), container.NewCenter(logo))
	title := canvas.NewText("PGP Client", theme.Color(theme.ColorNameForeground))
	title.TextStyle = fyne.TextStyle{Bold: true}
	title.TextSize = 17
	subtitle := canvas.NewText("OpenPGP toolkit", theme.Color(theme.ColorNamePlaceHolder))
	subtitle.TextSize = 11
	header := container.NewHBox(logoBadge, container.NewVBox(spacer(1, 2), title, subtitle))

	makeNav := func(id pageID, label string, icon fyne.Resource) *widget.Button {
		button := widget.NewButtonWithIcon(label, icon, func() { d.showPage(id) })
		button.Alignment = widget.ButtonAlignLeading
		d.navButtons[id] = button
		return button
	}
	settingsButton := widget.NewButtonWithIcon("Preferences", theme.SettingsIcon(), d.showSettings)
	settingsButton.Alignment = widget.ButtonAlignLeading
	lockButton := widget.NewButtonWithIcon("Lock now", theme.LogoutIcon(), func() {
		d.lockSensitiveSession("Sensitive session locked")
	})
	lockButton.Alignment = widget.ButtonAlignLeading

	background := canvas.NewRectangle(theme.Color(theme.ColorNameHeaderBackground))
	body := container.NewBorder(
		container.NewVBox(container.NewPadded(header), spacer(1, 8), canvas.NewLine(theme.Color(theme.ColorNameSeparator)), spacer(1, 8)),
		container.NewVBox(canvas.NewLine(theme.Color(theme.ColorNameSeparator)), spacer(1, 4), settingsButton, lockButton, spacer(1, 4)),
		nil, nil,
		container.NewVBox(
			sidebarSectionLabel("KEYS"),
			makeNav(pageKeyring, "Keyring", theme.StorageIcon()),
			spacer(1, 14),
			sidebarSectionLabel("OPERATIONS"),
			makeNav(pageEncrypt, "Encrypt", theme.LoginIcon()),
			makeNav(pageDecrypt, "Decrypt", theme.LogoutIcon()),
			makeNav(pageSign, "Sign", theme.DocumentCreateIcon()),
			makeNav(pageVerify, "Verify", theme.ConfirmIcon()),
		),
	)
	padded := container.NewPadded(body)
	return container.NewStack(background, spacer(224, 600), padded)
}

func (d *Desktop) mainMenu() *fyne.MainMenu {
	return fyne.NewMainMenu(
		fyne.NewMenu("File",
			fyne.NewMenuItem("Generate new key...", d.showGenerateKey),
			fyne.NewMenuItem("Import key...", d.importKeyDialog),
			fyne.NewMenuItemSeparator(),
			fyne.NewMenuItem("Create encrypted backup...", d.showBackup),
			fyne.NewMenuItem("Restore backup...", d.showRestore),
			fyne.NewMenuItemSeparator(),
			fyne.NewMenuItem("Quit", d.app.Quit),
		),
		fyne.NewMenu("Keys",
			fyne.NewMenuItem("Search server...", d.showKeyserverSearch),
			fyne.NewMenuItem("Lock session", func() {
				d.lockSensitiveSession("Sensitive session locked")
			}),
		),
		fyne.NewMenu("Help",
			fyne.NewMenuItem("About PGP Client", d.showAbout),
		),
	)
}

func (d *Desktop) showPage(id pageID) {
	d.page = id
	for navID, button := range d.navButtons {
		if navID == id {
			button.Importance = widget.HighImportance
		} else {
			button.Importance = widget.MediumImportance
		}
		button.Refresh()
	}
	var page fyne.CanvasObject
	switch id {
	case pageEncrypt:
		page = d.buildEncryptPage()
	case pageDecrypt:
		page = d.buildDecryptPage()
	case pageSign:
		page = d.buildSignPage()
	case pageVerify:
		page = d.buildVerifyPage()
	default:
		page = d.buildKeyringPage()
	}
	d.content.Objects = []fyne.CanvasObject{page}
	d.content.Refresh()
}

func (d *Desktop) reloadKeys() error {
	keys, err := d.service.ListKeys()
	if err != nil {
		return err
	}
	d.keys = keys
	return nil
}

func (d *Desktop) setStatus(text string) {
	d.status.SetText(text)
	d.setRevealPath("")
}

func (d *Desktop) installLifecycleLocks() {
	d.app.Lifecycle().SetOnExitedForeground(func() {
		d.lockSensitiveSession("Sensitive session locked after app moved to background")
	})
	d.app.Lifecycle().SetOnStopped(func() {
		d.lockSensitiveSession("Sensitive session locked")
	})
}

func (d *Desktop) lockSensitiveSession(status string) {
	d.cancelActiveOperation()
	d.service.LockNow()
	d.setStatus(status)
}

func (d *Desktop) setOutputStatus(text, path string) {
	d.status.SetText(text)
	d.setRevealPath(path)
}

func (d *Desktop) setRevealPath(path string) {
	d.revealPath = strings.TrimSpace(path)
	if d.reveal == nil {
		return
	}
	if d.revealPath == "" {
		d.reveal.Disable()
		return
	}
	d.reveal.Enable()
}

func (d *Desktop) runAsync(label string, work func() error, done func()) {
	progress := widget.NewProgressBarInfinite()
	progress.Start()
	modal := dialog.NewCustomWithoutButtons(label, container.NewPadded(progress), d.window)
	modal.Show()
	go func() {
		err := work()
		fyne.Do(func() {
			progress.Stop()
			modal.Hide()
			if err != nil {
				dialog.ShowError(err, d.window)
				d.setStatus("Failed: " + errorText(err))
				return
			}
			if done != nil {
				done()
			}
		})
	}()
}

func (d *Desktop) runCancelable(label string, work func(context.Context) error, done func()) {
	ctx, cancel := context.WithCancel(context.Background())
	d.setActiveCancel(cancel)

	progress := widget.NewProgressBarInfinite()
	progress.Start()
	cancelButton := widget.NewButtonWithIcon("Cancel", theme.CancelIcon(), cancel)
	modal := dialog.NewCustomWithoutButtons(label, container.NewVBox(container.NewPadded(progress), container.NewCenter(cancelButton)), d.window)
	modal.Show()
	go func() {
		err := work(ctx)
		fyne.Do(func() {
			d.clearActiveCancel()
			progress.Stop()
			modal.Hide()
			if errors.Is(err, context.Canceled) {
				d.setStatus("Canceled")
				return
			}
			if err != nil {
				dialog.ShowError(err, d.window)
				d.setStatus("Failed: " + errorText(err))
				return
			}
			if done != nil {
				done()
			}
		})
	}()
}

func (d *Desktop) runPassphraseAware(label string, attempt func(fingerprint string, passphrase []byte) error, done func()) {
	var run func(string, []byte)
	run = func(fingerprint string, passphrase []byte) {
		progress := widget.NewProgressBarInfinite()
		progress.Start()
		modal := dialog.NewCustomWithoutButtons(label, container.NewPadded(progress), d.window)
		modal.Show()
		go func() {
			err := attempt(fingerprint, passphrase)
			fyne.Do(func() {
				progress.Stop()
				modal.Hide()
				var required *model.PassphraseRequiredError
				if errors.As(err, &required) {
					d.promptPassphrase(required, func(secret []byte, remember bool) {
						if remember {
							if rememberErr := d.service.RememberPassphrase(required.Fingerprint, secret); rememberErr != nil {
								dialog.ShowError(rememberErr, d.window)
								return
							}
						}
						run(required.Fingerprint, secret)
					})
					return
				}
				if err != nil {
					dialog.ShowError(err, d.window)
					d.setStatus("Failed: " + errorText(err))
					return
				}
				if done != nil {
					done()
				}
			})
		}()
	}
	run("", nil)
}

func (d *Desktop) runPassphraseAwareCancelable(label string, attempt func(ctx context.Context, fingerprint string, passphrase []byte) error, done func()) {
	var run func(string, []byte)
	run = func(fingerprint string, passphrase []byte) {
		ctx, cancel := context.WithCancel(context.Background())
		d.setActiveCancel(cancel)

		progress := widget.NewProgressBarInfinite()
		progress.Start()
		cancelButton := widget.NewButtonWithIcon("Cancel", theme.CancelIcon(), cancel)
		modal := dialog.NewCustomWithoutButtons(label, container.NewVBox(container.NewPadded(progress), container.NewCenter(cancelButton)), d.window)
		modal.Show()
		go func() {
			err := attempt(ctx, fingerprint, passphrase)
			fyne.Do(func() {
				d.clearActiveCancel()
				progress.Stop()
				modal.Hide()
				if errors.Is(err, context.Canceled) {
					d.setStatus("Canceled")
					return
				}
				var required *model.PassphraseRequiredError
				if errors.As(err, &required) {
					d.promptPassphrase(required, func(secret []byte, remember bool) {
						if remember {
							if rememberErr := d.service.RememberPassphrase(required.Fingerprint, secret); rememberErr != nil {
								dialog.ShowError(rememberErr, d.window)
								return
							}
						}
						run(required.Fingerprint, secret)
					})
					return
				}
				if err != nil {
					dialog.ShowError(err, d.window)
					d.setStatus("Failed: " + errorText(err))
					return
				}
				if done != nil {
					done()
				}
			})
		}()
	}
	run("", nil)
}

func (d *Desktop) setActiveCancel(cancel context.CancelFunc) {
	d.activeMu.Lock()
	d.activeCancel = cancel
	d.activeMu.Unlock()
}

func (d *Desktop) clearActiveCancel() {
	d.activeMu.Lock()
	d.activeCancel = nil
	d.activeMu.Unlock()
}

func (d *Desktop) cancelActiveOperation() {
	d.activeMu.Lock()
	cancel := d.activeCancel
	d.activeCancel = nil
	d.activeMu.Unlock()
	if cancel != nil {
		cancel()
	}
}

func (d *Desktop) promptPassphrase(required *model.PassphraseRequiredError, retry func([]byte, bool)) {
	entry := widget.NewPasswordEntry()
	entry.SetPlaceHolder("Passphrase")
	remember := widget.NewCheck("Store in system vault", nil)
	content := container.NewVBox(
		widget.NewLabel("Unlock "+required.Identity),
		entry,
		remember,
	)
	prompt := dialog.NewCustomConfirm("Passphrase required", "Unlock", "Cancel", content, func(ok bool) {
		if !ok {
			return
		}
		passphrase := []byte(entry.Text)
		entry.SetText("")
		retry(passphrase, remember.Checked)
	}, d.window)
	prompt.Resize(fyne.NewSize(460, 230))
	prompt.Show()
}

func (d *Desktop) handleDrop(_ fyne.Position, uris []fyne.URI) {
	for _, uri := range uris {
		if uri.Scheme() == "file" {
			d.openPath(uri.Path())
			return
		}
	}
}

// openPath routes files received by drag-and-drop or operating-system file
// associations to the corresponding workflow.
func (d *Desktop) openPath(path string) {
	path = strings.TrimSpace(path)
	if path == "" {
		return
	}
	if info, err := os.Stat(path); err != nil || info.IsDir() {
		if err == nil {
			err = errors.New("received path is a folder")
		}
		d.setStatus("Invalid file: " + errorText(err))
		return
	}

	lower := strings.ToLower(path)
	prefix, _ := readPrefix(path, 16*1024)
	prefixText := string(prefix)
	isArmoredKey := strings.Contains(prefixText, "BEGIN PGP PUBLIC KEY BLOCK") || strings.Contains(prefixText, "BEGIN PGP PRIVATE KEY BLOCK")
	if strings.HasSuffix(lower, ".key") || strings.HasSuffix(lower, ".pub") || isArmoredKey {
		d.runAsync("Importing key...", func() error {
			data, err := os.ReadFile(path)
			if err != nil {
				return err
			}
			_, err = d.service.Import(data)
			return err
		}, func() {
			_ = d.reloadKeys()
			d.showPage(pageKeyring)
			d.setStatus("Key imported from " + filepath.Base(path))
		})
		return
	}
	if strings.HasSuffix(lower, ".sig") ||
		strings.Contains(prefixText, "BEGIN PGP SIGNATURE") ||
		strings.Contains(prefixText, "BEGIN PGP SIGNED MESSAGE") {
		d.pendingFile = path
		d.showPage(pageVerify)
		d.setStatus("Signature received: " + filepath.Base(path))
		return
	}
	if strings.HasSuffix(lower, ".gpg") || strings.HasSuffix(lower, ".pgp") || strings.HasSuffix(lower, ".asc") || strings.Contains(prefixText, "BEGIN PGP MESSAGE") {
		d.pendingFile = path
		d.showPage(pageDecrypt)
		d.setStatus("File received: " + filepath.Base(path))
		return
	}
	d.pendingFile = path
	d.showPage(pageEncrypt)
	d.setStatus("File received: " + filepath.Base(path))
}

func readPrefix(path string, limit int64) ([]byte, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer file.Close()
	return io.ReadAll(io.LimitReader(file, limit))
}

func (d *Desktop) showAbout() {
	text := widget.NewRichTextFromMarkdown(`# PGP Client

Cross-platform OpenPGP client in Go/Fyne.

- RSA 2048/3072/4096 keys
- Encryption, decryption, signing and verification
- System credential vault and session cache
- Backup Argon2id + AES-256-GCM
- HKP/HKPS servers

Independent implementation inspired by MacPGP's visual organization.`)
	text.Wrapping = fyne.TextWrapWord
	dialog.NewCustom("About", "Close", container.NewPadded(text), d.window).Show()
}
