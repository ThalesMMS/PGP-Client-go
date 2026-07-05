package ui

import (
	"context"
	"embed"
	"errors"
	"fmt"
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
	fynedesktop "fyne.io/fyne/v2/driver/desktop"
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
	sensitiveMu  sync.Mutex
	sensitive    map[*widget.Entry]struct{}
	stopSystem   func()
	stopValidity func()
	stopServices func()
	reminders    backupReminderScheduler
	speaker      fingerprintSpeaker
	textServices textServiceSelectionProvider

	navButtons map[pageID]*widget.Button
}

func New(service *pgpcore.Service) (*Desktop, error) {
	return newDesktopWithOptions(service, desktopOptions{
		systemLifecycle: newSystemLifecycleNotifier(),
		keyValidity:     newKeyValidityNotifier(),
		backupReminders: newBackupReminderScheduler(),
	})
}

type desktopOptions struct {
	systemLifecycle systemLifecycleNotifier
	keyValidity     keyValidityNotifier
	backupReminders backupReminderScheduler
	speaker         fingerprintSpeaker
	textServices    textServiceSelectionProvider
}

func newDesktopWithOptions(service *pgpcore.Service, options desktopOptions) (*Desktop, error) {
	if service == nil {
		return nil, errors.New("nil OpenPGP service")
	}
	if options.speaker == nil {
		options.speaker = newCommandFingerprintSpeaker()
	}
	application := fyneapp.NewWithID("com.thalesmms.pgpclientgo")
	application.Settings().SetTheme(MacPGPTheme{})
	if iconBytes, err := embeddedAssets.ReadFile("icon.png"); err == nil {
		application.SetIcon(fyne.NewStaticResource("pgp-client.png", iconBytes))
	}
	settings := service.Settings()
	window := application.NewWindow(localize(settings.Language, textAppTitle))
	window.Resize(fyne.NewSize(1280, 800))
	window.SetMaster()

	desktop := &Desktop{
		app:        application,
		window:     window,
		service:    service,
		content:    container.NewMax(),
		status:     widget.NewLabel(localize(settings.Language, textStatusReady)),
		workflow:   newWorkflowSessionState(settings),
		reminders:  options.backupReminders,
		speaker:    options.speaker,
		sensitive:  make(map[*widget.Entry]struct{}),
		navButtons: make(map[pageID]*widget.Button),
	}
	if options.textServices == nil {
		options.textServices = newTextServiceSelectionProvider(desktop)
	}
	desktop.textServices = options.textServices
	if err := desktop.reloadKeys(); err != nil {
		return nil, err
	}
	desktop.installLifecycleLocks(options.systemLifecycle)
	desktop.installKeyValidityRefresh(options.keyValidity)
	desktop.buildWindow()
	desktop.installTextServicesProvider()
	desktop.showBackupReminder()
	desktop.showPendingFinderSyncErrors()
	desktop.updateBackupReminderSchedule()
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

type backupReminderSchedule struct {
	ScheduleAt *time.Time
	Title      string
	Body       string
}

func backupReminderScheduleFor(settings model.Settings, now time.Time) backupReminderSchedule {
	if !settings.BackupReminderEnabled || settings.BackupReminderDays <= 0 {
		return backupReminderSchedule{}
	}
	var scheduleAt time.Time
	if settings.LastBackupAt == nil {
		scheduleAt = now.Add(24 * time.Hour)
	} else {
		scheduleAt = settings.LastBackupAt.Add(time.Duration(settings.BackupReminderDays) * 24 * time.Hour)
	}
	if !scheduleAt.After(now) {
		return backupReminderSchedule{}
	}
	return backupReminderSchedule{
		ScheduleAt: &scheduleAt,
		Title:      "Backup recommended",
		Body:       "Create an encrypted backup to keep recovery current.",
	}
}

func (d *Desktop) updateBackupReminderSchedule() {
	if d.reminders == nil {
		return
	}
	if err := d.reminders.Update(backupReminderScheduleFor(d.service.Settings(), time.Now())); err != nil {
		d.setStatus(fmt.Sprintf(d.tr(textStatusFailed), errorText(err)))
	}
}

func (d *Desktop) saveSettings(settings model.Settings) error {
	if err := d.service.SaveSettings(settings); err != nil {
		return err
	}
	d.updateBackupReminderSchedule()
	return nil
}

func (d *Desktop) markBackupCreated() error {
	if err := d.service.MarkBackupCreated(); err != nil {
		return err
	}
	d.updateBackupReminderSchedule()
	return nil
}

func Run(service *pgpcore.Service, initialPaths ...string) error {
	desktop, err := New(service)
	if err != nil {
		return err
	}
	desktop.openInitialPaths(initialPaths...)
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
	d.reveal = widget.NewButtonWithIcon(d.tr(textStatusReveal), theme.FolderOpenIcon(), func() {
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
	title := canvas.NewText(d.tr(textAppTitle), theme.Color(theme.ColorNameForeground))
	title.TextStyle = fyne.TextStyle{Bold: true}
	title.TextSize = 17
	subtitle := canvas.NewText(d.tr(textAppSubtitle), theme.Color(theme.ColorNamePlaceHolder))
	subtitle.TextSize = 11
	header := container.NewHBox(logoBadge, container.NewVBox(spacer(1, 2), title, subtitle))

	makeNav := func(id pageID, label string, icon fyne.Resource) *widget.Button {
		button := widget.NewButtonWithIcon(label, icon, func() { d.showPage(id) })
		button.Alignment = widget.ButtonAlignLeading
		d.navButtons[id] = button
		return button
	}
	settingsButton := widget.NewButtonWithIcon(d.tr(textPreferences), theme.SettingsIcon(), d.showSettings)
	settingsButton.Alignment = widget.ButtonAlignLeading
	lockButton := widget.NewButtonWithIcon(d.tr(textLockNow), theme.LogoutIcon(), func() {
		d.lockSensitiveSession(d.tr(textStatusLockedManual))
	})
	lockButton.Alignment = widget.ButtonAlignLeading

	background := canvas.NewRectangle(theme.Color(theme.ColorNameHeaderBackground))
	body := container.NewBorder(
		container.NewVBox(container.NewPadded(header), spacer(1, 8), canvas.NewLine(theme.Color(theme.ColorNameSeparator)), spacer(1, 8)),
		container.NewVBox(canvas.NewLine(theme.Color(theme.ColorNameSeparator)), spacer(1, 4), settingsButton, lockButton, spacer(1, 4)),
		nil, nil,
		container.NewVBox(
			sidebarSectionLabel(d.tr(textSidebarKeys)),
			makeNav(pageKeyring, d.tr(textNavKeyring), theme.StorageIcon()),
			spacer(1, 14),
			sidebarSectionLabel(d.tr(textSidebarActions)),
			makeNav(pageEncrypt, d.tr(textNavEncrypt), theme.LoginIcon()),
			makeNav(pageDecrypt, d.tr(textNavDecrypt), theme.LogoutIcon()),
			makeNav(pageSign, d.tr(textNavSign), theme.DocumentCreateIcon()),
			makeNav(pageVerify, d.tr(textNavVerify), theme.ConfirmIcon()),
		),
	)
	padded := container.NewPadded(body)
	return container.NewStack(background, spacer(224, 600), padded)
}

func (d *Desktop) mainMenu() *fyne.MainMenu {
	return fyne.NewMainMenu(
		fyne.NewMenu(d.tr(textMenuFile),
			menuItemWithShortcut(d.tr(textMenuNewKey), d.showGenerateKey, fyne.KeyN, fyne.KeyModifierShortcutDefault),
			menuItemWithShortcut(d.tr(textMenuImportKey), d.importKeyDialog, fyne.KeyI, fyne.KeyModifierShortcutDefault),
			fyne.NewMenuItemSeparator(),
			menuItemWithShortcut(d.tr(textMenuBackup), d.showBackup, fyne.KeyB, fyne.KeyModifierShortcutDefault|fyne.KeyModifierShift),
			menuItemWithShortcut(d.tr(textMenuRestore), d.showRestore, fyne.KeyR, fyne.KeyModifierShortcutDefault|fyne.KeyModifierShift),
			fyne.NewMenuItemSeparator(),
			menuItemWithShortcut(d.tr(textMenuEncryptClipboard), d.encryptClipboard, fyne.KeyE, fyne.KeyModifierShortcutDefault|fyne.KeyModifierShift),
			menuItemWithShortcut(d.tr(textMenuDecryptClipboard), d.decryptClipboard, fyne.KeyD, fyne.KeyModifierShortcutDefault|fyne.KeyModifierShift),
			fyne.NewMenuItemSeparator(),
			fyne.NewMenuItem(d.tr(textMenuQuit), d.app.Quit),
		),
		fyne.NewMenu(d.tr(textMenuKeys),
			menuItemWithShortcut(d.tr(textMenuSearch), d.showKeyserverSearch, fyne.KeyK, fyne.KeyModifierShortcutDefault),
			menuItemWithShortcut(d.tr(textMenuLock), func() {
				d.lockSensitiveSession(d.tr(textStatusLockedManual))
			}, fyne.KeyL, fyne.KeyModifierShortcutDefault|fyne.KeyModifierControl),
		),
		fyne.NewMenu(d.tr(textMenuHelp),
			fyne.NewMenuItem(d.tr(textMenuAbout), d.showAbout),
		),
	)
}

func menuItemWithShortcut(label string, action func(), key fyne.KeyName, modifier fyne.KeyModifier) *fyne.MenuItem {
	item := fyne.NewMenuItem(label, action)
	item.Shortcut = &fynedesktop.CustomShortcut{KeyName: key, Modifier: modifier}
	return item
}

func (d *Desktop) tr(key string) string {
	if d == nil || d.service == nil {
		return localize("", key)
	}
	return localize(d.service.Settings().Language, key)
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

func (d *Desktop) refreshKeyValidity() {
	if err := d.reloadKeys(); err != nil {
		d.setStatus(fmt.Sprintf(d.tr(textKeyringLoadError), errorText(err)))
		return
	}
	d.showPage(d.page)
}

func (d *Desktop) setStatus(text string) {
	d.status.SetText(text)
	d.setRevealPath("")
}

func (d *Desktop) installLifecycleLocks(systemLifecycle systemLifecycleNotifier) {
	d.app.Lifecycle().SetOnEnteredForeground(d.refreshKeyValidity)
	d.app.Lifecycle().SetOnExitedForeground(func() {
		d.lockSensitiveSession(d.tr(textStatusLockedBackground))
	})
	d.app.Lifecycle().SetOnStopped(func() {
		d.lockSensitiveSession(d.tr(textStatusLockedManual))
		d.stopSystemLifecycleLocks()
		d.stopKeyValidityRefresh()
		d.stopTextServicesProvider()
	})
	if systemLifecycle == nil {
		return
	}
	d.stopSystem = systemLifecycle.Start(func(event systemLifecycleEvent) {
		d.lockSensitiveSession(event.status(d.tr(textStatusLockedSystem)))
	})
}

func (d *Desktop) installKeyValidityRefresh(keyValidity keyValidityNotifier) {
	if keyValidity == nil {
		return
	}
	d.stopValidity = keyValidity.Start(d.refreshKeyValidity)
}

func (d *Desktop) installTextServicesProvider() {
	d.stopServices = startTextServicesProvider(d)
}

func (d *Desktop) lockSensitiveSession(status string) {
	d.cancelActiveOperation()
	d.clearSensitiveEntries()
	d.service.LockNow()
	d.setStatus(status)
}

func (d *Desktop) newSensitivePasswordEntry() *widget.Entry {
	entry := widget.NewPasswordEntry()
	d.registerSensitiveEntry(entry)
	return entry
}

func (d *Desktop) registerSensitiveEntry(entry *widget.Entry) {
	if d == nil || entry == nil {
		return
	}
	d.sensitiveMu.Lock()
	if d.sensitive == nil {
		d.sensitive = make(map[*widget.Entry]struct{})
	}
	d.sensitive[entry] = struct{}{}
	d.sensitiveMu.Unlock()
}

func (d *Desktop) clearSensitiveEntries() {
	if d == nil {
		return
	}
	d.sensitiveMu.Lock()
	entries := make([]*widget.Entry, 0, len(d.sensitive))
	for entry := range d.sensitive {
		entries = append(entries, entry)
	}
	d.sensitiveMu.Unlock()
	for _, entry := range entries {
		entry.SetText("")
	}
}

func (d *Desktop) stopSystemLifecycleLocks() {
	if d.stopSystem == nil {
		return
	}
	stop := d.stopSystem
	d.stopSystem = nil
	stop()
}

func (d *Desktop) stopKeyValidityRefresh() {
	if d.stopValidity == nil {
		return
	}
	stop := d.stopValidity
	d.stopValidity = nil
	stop()
}

func (d *Desktop) stopTextServicesProvider() {
	if d.stopServices == nil {
		return
	}
	stop := d.stopServices
	d.stopServices = nil
	stop()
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
				d.setStatus(fmt.Sprintf(d.tr(textStatusFailed), errorText(err)))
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
	cancelButton := widget.NewButtonWithIcon(d.tr(textActionCancel), theme.CancelIcon(), cancel)
	modal := dialog.NewCustomWithoutButtons(label, container.NewVBox(container.NewPadded(progress), container.NewCenter(cancelButton)), d.window)
	modal.Show()
	go func() {
		err := work(ctx)
		fyne.Do(func() {
			d.clearActiveCancel()
			progress.Stop()
			modal.Hide()
			if errors.Is(err, context.Canceled) {
				d.setStatus(d.tr(textStatusCanceled))
				return
			}
			if err != nil {
				dialog.ShowError(err, d.window)
				d.setStatus(fmt.Sprintf(d.tr(textStatusFailed), errorText(err)))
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
					d.setStatus(fmt.Sprintf(d.tr(textStatusFailed), errorText(err)))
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
		cancelButton := widget.NewButtonWithIcon(d.tr(textActionCancel), theme.CancelIcon(), cancel)
		modal := dialog.NewCustomWithoutButtons(label, container.NewVBox(container.NewPadded(progress), container.NewCenter(cancelButton)), d.window)
		modal.Show()
		go func() {
			err := attempt(ctx, fingerprint, passphrase)
			fyne.Do(func() {
				d.clearActiveCancel()
				progress.Stop()
				modal.Hide()
				if errors.Is(err, context.Canceled) {
					d.setStatus(d.tr(textStatusCanceled))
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
					d.setStatus(fmt.Sprintf(d.tr(textStatusFailed), errorText(err)))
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
	entry := d.newSensitivePasswordEntry()
	entry.SetPlaceHolder(d.tr(textPassphrasePlaceholder))
	remember := widget.NewCheck(d.tr(textPassphraseRemember), nil)
	content := container.NewVBox(
		widget.NewLabel(fmt.Sprintf(d.tr(textPassphraseUnlockLabel), required.Identity)),
		entry,
		remember,
	)
	prompt := dialog.NewCustomConfirm(d.tr(textPassphraseRequired), d.tr(textPassphraseUnlock), d.tr(textActionCancel), content, func(ok bool) {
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
func (d *Desktop) openInitialPaths(initialPaths ...string) {
	paths := nonEmptyPaths(initialPaths)
	if len(paths) > 1 && allPlaintextOpenFiles(paths) {
		d.openPlaintextBatch(paths)
		return
	}
	if len(paths) > 1 && allEncryptedOpenFiles(paths) {
		d.openEncryptedBatch(paths)
		return
	}
	for _, path := range paths {
		d.openPath(path)
		return
	}
}

func nonEmptyPaths(paths []string) []string {
	result := make([]string, 0, len(paths))
	for _, path := range paths {
		path = strings.TrimSpace(path)
		if path != "" {
			result = append(result, path)
		}
	}
	return result
}

func allPlaintextOpenFiles(paths []string) bool {
	if len(paths) == 0 {
		return false
	}
	for _, path := range paths {
		if !isPlaintextOpenFile(path) {
			return false
		}
	}
	return true
}

func allEncryptedOpenFiles(paths []string) bool {
	if len(paths) == 0 {
		return false
	}
	for _, path := range paths {
		if !isEncryptedOpenFile(path) {
			return false
		}
	}
	return true
}

func isPlaintextOpenFile(path string) bool {
	info, err := os.Stat(path)
	if err != nil || info.IsDir() {
		return false
	}
	lower := strings.ToLower(path)
	prefix, _ := readPrefix(path, 16*1024)
	prefixText := string(prefix)
	if strings.Contains(prefixText, "BEGIN PGP PUBLIC KEY BLOCK") ||
		strings.Contains(prefixText, "BEGIN PGP PRIVATE KEY BLOCK") ||
		strings.Contains(prefixText, "BEGIN PGP SIGNATURE") ||
		strings.Contains(prefixText, "BEGIN PGP SIGNED MESSAGE") ||
		strings.Contains(prefixText, "BEGIN PGP MESSAGE") {
		return false
	}
	return !strings.HasSuffix(lower, ".key") &&
		!strings.HasSuffix(lower, ".pub") &&
		!strings.HasSuffix(lower, ".sig") &&
		!strings.HasSuffix(lower, ".gpg") &&
		!strings.HasSuffix(lower, ".pgp") &&
		!strings.HasSuffix(lower, ".asc")
}

func isEncryptedOpenFile(path string) bool {
	info, err := os.Stat(path)
	if err != nil || info.IsDir() {
		return false
	}
	lower := strings.ToLower(path)
	prefix, _ := readPrefix(path, 16*1024)
	prefixText := string(prefix)
	return strings.HasSuffix(lower, ".gpg") ||
		strings.HasSuffix(lower, ".pgp") ||
		strings.Contains(prefixText, "BEGIN PGP MESSAGE")
}

func (d *Desktop) openPlaintextBatch(paths []string) {
	batch := encryptBatchFiles(paths)
	if len(batch) == 0 {
		return
	}
	d.workflow.Encrypt.FileInputPaths = batch
	d.pendingFile = batch[0]
	d.showPage(pageEncrypt)
	d.setStatus(fmt.Sprintf(d.tr(textStatusFileReceived), filepath.Base(batch[0])))
}

func (d *Desktop) openEncryptedBatch(paths []string) {
	batch := encryptBatchFiles(paths)
	if len(batch) == 0 {
		return
	}
	d.workflow.Decrypt.FileInputPaths = batch
	d.pendingFile = batch[0]
	d.showPage(pageDecrypt)
	d.setStatus(fmt.Sprintf(d.tr(textStatusFileReceived), filepath.Base(batch[0])))
}

func (d *Desktop) openPath(path string) {
	path = strings.TrimSpace(path)
	if path == "" {
		return
	}
	if info, err := os.Stat(path); err != nil || info.IsDir() {
		if err == nil {
			err = errors.New("received path is a folder")
		}
		d.setStatus(fmt.Sprintf(d.tr(textStatusInvalidFile), errorText(err)))
		return
	}

	lower := strings.ToLower(path)
	prefix, _ := readPrefix(path, 16*1024)
	prefixText := string(prefix)
	isArmoredKey := strings.Contains(prefixText, "BEGIN PGP PUBLIC KEY BLOCK") || strings.Contains(prefixText, "BEGIN PGP PRIVATE KEY BLOCK")
	if strings.HasSuffix(lower, ".key") || strings.HasSuffix(lower, ".pub") || isArmoredKey {
		d.runAsync(d.tr(textStatusImportingKey), func() error {
			data, err := os.ReadFile(path)
			if err != nil {
				return err
			}
			_, err = d.service.Import(data)
			return err
		}, func() {
			_ = d.reloadKeys()
			d.showPage(pageKeyring)
			d.setStatus(fmt.Sprintf(d.tr(textStatusKeyImportedFrom), filepath.Base(path)))
		})
		return
	}
	if strings.HasSuffix(lower, ".sig") ||
		strings.Contains(prefixText, "BEGIN PGP SIGNATURE") ||
		strings.Contains(prefixText, "BEGIN PGP SIGNED MESSAGE") {
		d.pendingFile = path
		d.showPage(pageVerify)
		d.setStatus(fmt.Sprintf(d.tr(textStatusSignatureReceived), filepath.Base(path)))
		return
	}
	if strings.HasSuffix(lower, ".gpg") || strings.HasSuffix(lower, ".pgp") || strings.HasSuffix(lower, ".asc") || strings.Contains(prefixText, "BEGIN PGP MESSAGE") {
		d.pendingFile = path
		d.showPage(pageDecrypt)
		d.setStatus(fmt.Sprintf(d.tr(textStatusFileReceived), filepath.Base(path)))
		return
	}
	if !d.applyShareExtensionHandoff(path) {
		d.workflow.Encrypt.FileInputPaths = []string{path}
	}
	d.pendingFile = path
	d.showPage(pageEncrypt)
	d.setStatus(fmt.Sprintf(d.tr(textStatusFileReceived), filepath.Base(path)))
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
	text := widget.NewRichTextFromMarkdown(d.tr(textAboutBody))
	text.Wrapping = fyne.TextWrapWord
	dialog.NewCustom(d.tr(textAboutTitle), d.tr(textAboutClose), container.NewPadded(text), d.window).Show()
}
