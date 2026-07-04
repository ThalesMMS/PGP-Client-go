package ui

import (
	"errors"
	"fmt"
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
	armor := widget.NewCheck(d.tr(textSettingsDefaultArmor), nil)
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
	remember := widget.NewCheck(d.tr(textSettingsRemember), nil)
	remember.SetChecked(current.RememberPassphrases)
	cache := widget.NewEntry()
	cache.SetText(strconv.Itoa(current.PassphraseCacheMinutes))
	clearVault := widget.NewButton(d.tr(textSettingsClearVault), func() {
		dialog.ShowConfirm(d.tr(textSettingsClearVaultTitle), d.tr(textSettingsClearVaultConf), func(ok bool) {
			if !ok {
				return
			}
			if err := d.service.ClearStoredPassphrases(); err != nil {
				dialog.ShowError(err, d.window)
				return
			}
			d.setStatus(d.tr(textSettingsVaultCleared))
		}, d.window)
	})
	confirmDelete := widget.NewCheck(d.tr(textSettingsConfirmDel), nil)
	confirmDelete.SetChecked(current.ConfirmBeforeDelete)
	showFullID := widget.NewCheck(d.tr(textSettingsShowFullID), nil)
	showFullID.SetChecked(current.ShowFullKeyID)
	warnTrust := widget.NewCheck(d.tr(textSettingsWarnTrust), nil)
	warnTrust.SetChecked(current.WarnOnUntrustedRecipient)
	enabledKeyservers := model.NormalizeEnabledKeyservers(current.EnabledKeyservers)
	defaultKeyserver := model.NormalizeKeyserverURL(current.DefaultKeyserver)
	if defaultKeyserver == "" {
		defaultKeyserver = model.PreferredDefaultKeyserver(enabledKeyservers)
	}
	keyserver := widget.NewSelectEntry(keyserverSelectOptions(enabledKeyservers, defaultKeyserver))
	keyserver.SetText(defaultKeyserver)
	keyserverPresets := model.KeyserverPresets()
	keyserverPresetChecks := make([]*widget.Check, 0, len(keyserverPresets))
	allowedInsecureKeyservers := model.NormalizeAllowedInsecureKeyservers(current.AllowedInsecureKeyservers)
	insecureKeyserverChecks := make([]*widget.Check, len(keyserverPresets))
	for i, preset := range keyserverPresets {
		check := widget.NewCheck(preset.Name, nil)
		check.SetChecked(model.KeyserverURLIsEnabled(enabledKeyservers, preset.URL))
		keyserverPresetChecks = append(keyserverPresetChecks, check)
		if !preset.Secure {
			insecureCheck := widget.NewCheck(fmt.Sprintf(d.tr(textSettingsInsecureFor), preset.Name), nil)
			insecureCheck.SetChecked(current.AllowInsecureKeyserverLookup || model.KeyserverURLIsInsecureAllowed(allowedInsecureKeyservers, preset.URL))
			insecureKeyserverChecks[i] = insecureCheck
		}
	}
	updateKeyserverOptions := func() {
		enabled := selectedPresetKeyservers(keyserverPresets, keyserverPresetChecks)
		if len(enabled) == 0 {
			enabled = model.DefaultEnabledKeyservers()
		}
		if model.KeyserverURLIsPreset(keyserver.Text) && !model.KeyserverURLIsEnabled(enabled, keyserver.Text) {
			keyserver.SetText(model.PreferredDefaultKeyserver(enabled))
		}
		keyserver.SetOptions(keyserverSelectOptions(enabled, keyserver.Text))
	}
	for _, check := range keyserverPresetChecks {
		check := check
		check.OnChanged = func(checked bool) {
			if !checked && len(selectedPresetKeyservers(keyserverPresets, keyserverPresetChecks)) == 0 {
				check.SetChecked(true)
				return
			}
			updateKeyserverOptions()
		}
	}
	keyserverTimeoutSeconds := current.KeyserverTimeoutSeconds
	if !model.SupportsKeyserverTimeoutSeconds(keyserverTimeoutSeconds) {
		keyserverTimeoutSeconds = model.DefaultKeyserverTimeoutSeconds
	}
	keyserverTimeout := widget.NewSelect(keyserverTimeoutOptions(), nil)
	keyserverTimeout.SetSelected(strconv.Itoa(keyserverTimeoutSeconds))
	backupReminder := widget.NewCheck(d.tr(textSettingsBackupEnable), nil)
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
		section(d.tr(textSettingsEncryption),
			widget.NewForm(
				widget.NewFormItem(d.tr(textSettingsDefaultAlg), algorithm),
				widget.NewFormItem(d.tr(textSettingsDefaultSize), bits),
				widget.NewFormItem(d.tr(textSettingsDefaultExp), expiry),
			),
			armor,
		),
		section(d.tr(textSettingsSecurity),
			remember,
			widget.NewForm(widget.NewFormItem(d.tr(textSettingsCache), cache)),
			confirmDelete,
			warnTrust,
		),
		section(d.tr(textSettingsVault),
			muted(d.tr(textSettingsClearVaultMsg)),
			clearVault,
		),
		section(d.tr(textSettingsInterface),
			widget.NewForm(widget.NewFormItem(d.tr(textSettingsLanguage), language)),
			showFullID,
		),
	)
	keyserverSettings := []fyne.CanvasObject{widget.NewLabel(d.tr(textSettingsEnabledServers))}
	for _, check := range keyserverPresetChecks {
		keyserverSettings = append(keyserverSettings, check)
	}
	for _, check := range insecureKeyserverChecks {
		if check != nil {
			keyserverSettings = append(keyserverSettings, check)
		}
	}
	keyserverSettings = append(keyserverSettings,
		widget.NewForm(
			widget.NewFormItem(d.tr(textSettingsDefaultServer), keyserver),
			widget.NewFormItem(d.tr(textSettingsServerTimeout), keyserverTimeout),
		),
	)
	network := container.NewVBox(
		section(d.tr(textSettingsKeyserver), keyserverSettings...),
		section(d.tr(textSettingsBackup),
			backupReminder,
			muted(d.tr(textSettingsBackupNotify)),
			widget.NewForm(widget.NewFormItem(d.tr(textSettingsBackupDays), backupDays)),
		),
	)
	tabs := container.NewAppTabs(
		container.NewTabItem(d.tr(textSettingsGeneral), container.NewVScroll(general)),
		container.NewTabItem(d.tr(textSettingsNetwork), container.NewVScroll(network)),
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
			dialog.ShowError(errors.New(d.tr(textSettingsErrExpiry)), d.window)
			return
		}
		cacheMinutes, err := strconv.Atoi(strings.TrimSpace(cache.Text))
		if err != nil || cacheMinutes < 1 {
			dialog.ShowError(errors.New(d.tr(textSettingsErrCache)), d.window)
			return
		}
		reminderDays, err := strconv.Atoi(strings.TrimSpace(backupDays.Text))
		if err != nil || reminderDays < 0 {
			dialog.ShowError(errors.New(d.tr(textSettingsErrBackup)), d.window)
			return
		}
		keyserverTimeoutSeconds, err := strconv.Atoi(keyserverTimeout.Selected)
		if err != nil || !model.SupportsKeyserverTimeoutSeconds(keyserverTimeoutSeconds) {
			dialog.ShowError(errors.New(d.tr(textSettingsErrTimeout)), d.window)
			return
		}
		enabledKeyservers := selectedPresetKeyservers(keyserverPresets, keyserverPresetChecks)
		allowedInsecureKeyservers := selectedAllowedInsecureKeyservers(keyserverPresets, insecureKeyserverChecks)
		keyserverURL := model.NormalizeKeyserverURL(keyserver.Text)
		if current.AllowInsecureKeyserverLookup &&
			model.KeyserverURLIsInsecure(keyserverURL) &&
			!model.KeyserverURLIsInsecureAllowed(allowedInsecureKeyservers, keyserverURL) {
			allowedInsecureKeyservers = append(allowedInsecureKeyservers, keyserverURL)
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
			EnabledKeyservers:            enabledKeyservers,
			DefaultKeyserver:             keyserverURL,
			KeyserverTimeoutSeconds:      keyserverTimeoutSeconds,
			AllowedInsecureKeyservers:    allowedInsecureKeyservers,
			AllowInsecureKeyserverLookup: false,
			BackupReminderEnabled:        backupReminder.Checked,
			BackupReminderDays:           reminderDays,
			LastBackupAt:                 current.LastBackupAt,
			WarnOnUntrustedRecipient:     warnTrust.Checked,
		}
		if err := d.saveSettings(settings); err != nil {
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

func keyserverSelectOptions(enabled []string, current string) []string {
	options := model.NormalizeEnabledKeyservers(enabled)
	current = model.NormalizeKeyserverURL(current)
	if current == "" || model.KeyserverURLIsEnabled(options, current) {
		return options
	}
	return append(options, current)
}

func selectedPresetKeyservers(presets []model.KeyserverPreset, checks []*widget.Check) []string {
	selected := make([]string, 0, len(presets))
	for i, preset := range presets {
		if i >= len(checks) {
			break
		}
		if checks[i].Checked {
			selected = append(selected, preset.URL)
		}
	}
	return selected
}

func selectedAllowedInsecureKeyservers(presets []model.KeyserverPreset, checks []*widget.Check) []string {
	selected := make([]string, 0, len(presets))
	for i, preset := range presets {
		if i >= len(checks) || checks[i] == nil {
			continue
		}
		if checks[i].Checked {
			selected = append(selected, preset.URL)
		}
	}
	return selected
}

func keyserverTimeoutOptions() []string {
	options := model.SupportedKeyserverTimeoutSeconds()
	labels := make([]string, 0, len(options))
	for _, seconds := range options {
		labels = append(labels, strconv.Itoa(seconds))
	}
	return labels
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
