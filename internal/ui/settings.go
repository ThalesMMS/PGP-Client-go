package ui

import (
	"errors"
	"strconv"
	"strings"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/widget"

	"github.com/ThalesMMS/PGP-Client-go/internal/model"
)

func (d *Desktop) showSettings() {
	current := d.service.Settings()
	language := widget.NewSelect(languageOptions(), nil)
	language.SetSelected(languageLabel(current.Language))
	armor := widget.NewCheck("Use ASCII armor by default", nil)
	armor.SetChecked(current.DefaultArmor)
	algorithm := widget.NewSelect(keyAlgorithmOptions(), nil)
	bits := widget.NewSelect(nil, nil)
	algorithm.OnChanged = func(value string) {
		setKeySizeOptions(bits, value, 0)
	}
	algorithm.SetSelected(model.NormalizeDefaultKeyAlgorithm(current.DefaultKeyAlgorithm))
	setKeySizeOptions(bits, algorithm.Selected, current.DefaultKeyBits)
	expiry := widget.NewEntry()
	expiry.SetText(strconv.Itoa(current.DefaultExpiryDays))
	remember := widget.NewCheck("Suggest storing passphrases in the system vault", nil)
	remember.SetChecked(current.RememberPassphrases)
	cache := widget.NewEntry()
	cache.SetText(strconv.Itoa(current.PassphraseCacheMinutes))
	confirmDelete := widget.NewCheck("Confirm before deleting keys", nil)
	confirmDelete.SetChecked(current.ConfirmBeforeDelete)
	showFullID := widget.NewCheck("Show full Key ID", nil)
	showFullID.SetChecked(current.ShowFullKeyID)
	warnTrust := widget.NewCheck("Warn about recipients without local trust", nil)
	warnTrust.SetChecked(current.WarnOnUntrustedRecipient)
	keyserver := widget.NewSelectEntry([]string{
		"https://keys.openpgp.org",
		"https://keyserver.ubuntu.com",
	})
	keyserver.SetText(current.DefaultKeyserver)
	insecureLookup := widget.NewCheck("Allow HKP/HTTP search and refresh", nil)
	insecureLookup.SetChecked(current.AllowInsecureKeyserverLookup)
	backupReminder := widget.NewCheck("Enable backup reminders", nil)
	backupReminder.SetChecked(current.BackupReminderEnabled)
	backupDays := widget.NewEntry()
	backupDays.SetText(strconv.Itoa(current.BackupReminderDays))
	backupReminder.OnChanged = func(checked bool) {
		if checked {
			backupDays.Enable()
			return
		}
		backupDays.Disable()
	}
	backupReminder.OnChanged(backupReminder.Checked)

	general := container.NewVBox(
		section("Encryption",
			widget.NewForm(
				widget.NewFormItem("Default algorithm", algorithm),
				widget.NewFormItem("Default key size", bits),
				widget.NewFormItem("Default expiration (days)", expiry),
			),
			armor,
		),
		section("Security",
			remember,
			widget.NewForm(widget.NewFormItem("Passphrase cache (min)", cache)),
			confirmDelete,
			warnTrust,
		),
		section("Interface",
			widget.NewForm(widget.NewFormItem(d.tr(textSettingsLanguage), language)),
			showFullID,
		),
	)
	network := container.NewVBox(
		section("Keyserver",
			widget.NewForm(widget.NewFormItem("Server", keyserver)),
			insecureLookup,
		),
		section("Backup",
			backupReminder,
			widget.NewForm(widget.NewFormItem("Reminder (days)", backupDays)),
		),
	)
	tabs := container.NewAppTabs(
		container.NewTabItem(d.tr(textSettingsGeneral), container.NewVScroll(general)),
		container.NewTabItem("Network and backup", container.NewVScroll(network)),
	)
	tabs.SetTabLocation(container.TabLocationTop)

	prompt := dialog.NewCustomConfirm(d.tr(textSettingsTitle), d.tr(textSettingsSave), d.tr(textSettingsCancel), tabs, func(ok bool) {
		if !ok {
			return
		}
		keyBits, err := strconv.Atoi(bits.Selected)
		if err != nil {
			dialog.ShowError(err, d.window)
			return
		}
		expiryDays, err := strconv.Atoi(strings.TrimSpace(expiry.Text))
		if err != nil || expiryDays < 0 {
			dialog.ShowError(errors.New("invalid default expiration"), d.window)
			return
		}
		cacheMinutes, err := strconv.Atoi(strings.TrimSpace(cache.Text))
		if err != nil || cacheMinutes < 1 {
			dialog.ShowError(errors.New("cache must be at least 1 minute"), d.window)
			return
		}
		reminderDays, err := strconv.Atoi(strings.TrimSpace(backupDays.Text))
		if err != nil || reminderDays < 0 {
			dialog.ShowError(errors.New("invalid backup interval"), d.window)
			return
		}
		settings := model.Settings{
			Language:                     languageCode(language.Selected),
			DefaultArmor:                 armor.Checked,
			DefaultKeyAlgorithm:          model.NormalizeDefaultKeyAlgorithm(algorithm.Selected),
			DefaultKeyBits:               keyBits,
			DefaultExpiryDays:            expiryDays,
			RememberPassphrases:          remember.Checked,
			PassphraseCacheMinutes:       cacheMinutes,
			ConfirmBeforeDelete:          confirmDelete.Checked,
			ShowFullKeyID:                showFullID.Checked,
			DefaultKeyserver:             strings.TrimSpace(keyserver.Text),
			AllowInsecureKeyserverLookup: insecureLookup.Checked,
			BackupReminderEnabled:        backupReminder.Checked,
			BackupReminderDays:           reminderDays,
			LastBackupAt:                 current.LastBackupAt,
			WarnOnUntrustedRecipient:     warnTrust.Checked,
		}
		if err := d.service.SaveSettings(settings); err != nil {
			dialog.ShowError(err, d.window)
			return
		}
		d.buildWindow()
		d.setStatus(d.tr(textSettingsSaved))
	}, d.window)
	prompt.Resize(fyne.NewSize(680, 600))
	prompt.Show()
}

func keyAlgorithmOptions() []string {
	return []string{model.KeyAlgorithmRSA, model.KeyAlgorithmECDSA, model.KeyAlgorithmEdDSA}
}

func setKeySizeOptions(bits *widget.Select, algorithm string, preferred int) {
	options := model.SupportedKeyBitsForAlgorithm(algorithm)
	labels := make([]string, 0, len(options))
	for _, option := range options {
		labels = append(labels, strconv.Itoa(option))
	}
	bits.Options = labels
	if !model.SupportsKeyBitsForAlgorithm(algorithm, preferred) {
		preferred = model.DefaultKeyBitsForAlgorithm(algorithm)
	}
	bits.SetSelected(strconv.Itoa(preferred))
	if len(labels) == 1 {
		bits.Disable()
	} else {
		bits.Enable()
	}
	bits.Refresh()
}
