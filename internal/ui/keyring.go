package ui

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"sort"
	"strconv"
	"strings"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"
	"github.com/ProtonMail/go-crypto/openpgp/packet"

	"github.com/ThalesMMS/PGP-Client-go/internal/model"
)

func (d *Desktop) buildKeyringPage() fyne.CanvasObject {
	if err := d.reloadKeys(); err != nil {
		return center(widget.NewLabel(fmt.Sprintf(d.tr(textKeyringLoadError), err.Error())))
	}

	search := widget.NewEntry()
	search.SetPlaceHolder(d.tr(textKeyringSearch))
	filterAll := d.tr(textKeyringFilterAll)
	filterSecret := d.tr(textKeyringFilterSecret)
	filterPublic := d.tr(textKeyringFilterPublic)
	filterInvalid := d.tr(textKeyringFilterInvalid)
	filter := widget.NewSelect([]string{filterAll, filterSecret, filterPublic, filterInvalid}, nil)
	filter.SetSelected(filterAll)
	sortName := d.tr(textKeyringSortName)
	sortCreated := d.tr(textKeyringSortCreated)
	sortKeyID := d.tr(textKeyringSortKeyID)
	sortBy := widget.NewSelect([]string{sortName, sortCreated, sortKeyID}, nil)
	sortBy.SetSelected(sortName)

	filtered := append([]model.KeyInfo(nil), d.keys...)
	selectedFingerprint := ""
	details := container.NewMax(center(muted(d.tr(textKeyringSelectKey))))

	var list *widget.List
	apply := func() {
		query := strings.ToLower(strings.TrimSpace(search.Text))
		filtered = filtered[:0]
		for _, key := range d.keys {
			matchesQuery := query == "" || strings.Contains(strings.ToLower(strings.Join([]string{
				key.Name, key.Email, key.KeyID, key.Fingerprint, strings.Join(key.UserIDs, " "),
			}, " ")), query)
			if !matchesQuery {
				continue
			}
			switch filter.Selected {
			case filterSecret:
				if !key.IsPrivate {
					continue
				}
			case filterPublic:
				if key.IsPrivate {
					continue
				}
			case filterInvalid:
				if !key.Expired && !key.Revoked {
					continue
				}
			}
			filtered = append(filtered, key)
		}
		sort.SliceStable(filtered, func(i, j int) bool {
			switch sortBy.Selected {
			case sortCreated:
				return filtered[i].CreatedAt.After(filtered[j].CreatedAt)
			case sortKeyID:
				return filtered[i].KeyID < filtered[j].KeyID
			default:
				return strings.ToLower(filtered[i].DisplayName()) < strings.ToLower(filtered[j].DisplayName())
			}
		})
		if list != nil {
			list.Refresh()
		}
	}

	list = widget.NewList(
		func() int { return len(filtered) },
		func() fyne.CanvasObject {
			avatar, _, _ := monogram(40)
			name := widget.NewLabelWithStyle("Name", fyne.TextAlignLeading, fyne.TextStyle{Bold: true})
			identity := subtleText("email")
			keyID := subtleText("A1B2C3D4")
			text := container.NewVBox(name, identity, keyID)
			textWithSize := container.NewStack(spacer(240, 70), text)
			row := container.NewBorder(nil, canvas.NewLine(theme.Color(theme.ColorNameSeparator)), avatar, nil,
				container.NewPadded(textWithSize))
			return row
		},
		func(id widget.ListItemID, object fyne.CanvasObject) {
			if id < 0 || id >= len(filtered) {
				return
			}
			key := filtered[id]
			row := object.(*fyne.Container)
			avatar := row.Objects[2].(*fyne.Container)
			circle := avatar.Objects[1].(*canvas.Rectangle)
			initials := avatar.Objects[2].(*fyne.Container).Objects[0].(*canvas.Text)
			seed := key.Fingerprint
			if seed == "" {
				seed = key.KeyID
			}
			styleMonogram(circle, initials, key.DisplayName(), seed)
			paddedText := row.Objects[0].(*fyne.Container)
			textStack := paddedText.Objects[0].(*fyne.Container)
			text := textStack.Objects[1].(*fyne.Container)
			text.Objects[0].(*widget.Label).SetText(key.DisplayName())
			identity := key.Email
			if identity == "" {
				identity = keyKind(d.service.Settings().Language, key)
			}
			text.Objects[1].(*canvas.Text).Text = identity
			text.Objects[1].(*canvas.Text).Refresh()
			status := d.visibleKeyID(key)
			if key.Revoked {
				status += " - REVOKED"
			} else if key.Expired {
				status += " - EXPIRED"
			}
			text.Objects[2].(*canvas.Text).Text = status
			text.Objects[2].(*canvas.Text).Refresh()
		},
	)
	list.OnSelected = func(id widget.ListItemID) {
		if id < 0 || id >= len(filtered) {
			return
		}
		selectedFingerprint = filtered[id].Fingerprint
		details.Objects = []fyne.CanvasObject{d.buildKeyDetails(filtered[id])}
		details.Refresh()
	}

	search.OnChanged = func(string) { apply() }
	filter.OnChanged = func(string) { apply() }
	sortBy.OnChanged = func(string) { apply() }

	toolbar := container.NewHBox(
		widget.NewButtonWithIcon(d.tr(textKeyringNew), theme.ContentAddIcon(), d.showGenerateKey),
		widget.NewButtonWithIcon(d.tr(textKeyringImport), theme.DownloadIcon(), d.importKeyDialog),
		widget.NewButtonWithIcon(d.tr(textKeyringServer), theme.SearchIcon(), d.showKeyserverSearch),
		layout.NewSpacer(),
		widget.NewButtonWithIcon(d.tr(textKeyringRefresh), theme.ViewRefreshIcon(), func() {
			if err := d.reloadKeys(); err != nil {
				dialog.ShowError(err, d.window)
				return
			}
			d.showPage(pageKeyring)
		}),
	)
	controls := container.NewGridWithColumns(2, filter, sortBy)
	middle := container.NewBorder(
		container.NewVBox(pageHeader(d.tr(textNavKeyring), fmt.Sprintf(d.tr(textKeyringCountFormat), len(d.keys))), toolbar, controls, search, canvas.NewLine(theme.Color(theme.ColorNameSeparator))),
		nil, nil, nil,
		list,
	)
	middlePanel := container.NewStack(spacer(360, 600), middle)

	if len(filtered) > 0 {
		selectedFingerprint = filtered[0].Fingerprint
		list.Select(0)
	} else {
		empty := card(
			center(widget.NewIcon(theme.StorageIcon())),
			center(heading(d.tr(textKeyringNoKeys))),
			center(muted(d.tr(textKeyringNoKeysHelp))),
			center(container.NewHBox(
				widget.NewButtonWithIcon(d.tr(textKeyringGenerateKey), theme.ContentAddIcon(), d.showGenerateKey),
				widget.NewButtonWithIcon(d.tr(textKeyringImport), theme.DownloadIcon(), d.importKeyDialog),
			)),
		)
		details.Objects = []fyne.CanvasObject{center(empty)}
	}

	split := container.NewHSplit(middlePanel, details)
	split.Offset = 0.34
	_ = selectedFingerprint
	apply()
	return split
}

func (d *Desktop) buildKeyDetails(info model.KeyInfo) fyne.CanvasObject {
	avatar, circle, initials := monogram(56)
	seed := info.Fingerprint
	if seed == "" {
		seed = info.KeyID
	}
	styleMonogram(circle, initials, info.DisplayName(), seed)
	name := canvas.NewText(info.DisplayName(), theme.Color(theme.ColorNameForeground))
	name.TextStyle = fyne.TextStyle{Bold: true}
	name.TextSize = 20
	identity := muted(info.Email)
	language := d.service.Settings().Language
	kind := widget.NewLabel(keyKind(language, info))
	kind.Importance = widget.WarningImportance
	title := container.NewHBox(avatar, container.NewVBox(spacer(1, 2), name, identity, kind))

	exportPublic := widget.NewButtonWithIcon(d.tr(textKeydetailsPublic), theme.UploadIcon(), func() { d.exportKeyDialog(info, false) })
	exportPrivate := widget.NewButtonWithIcon(d.tr(textKeydetailsPrivate), theme.WarningIcon(), func() { d.exportKeyDialog(info, true) })
	if !info.IsPrivate {
		exportPrivate.Disable()
	}
	deleteButton := widget.NewButtonWithIcon(d.tr(textKeydetailsDelete), theme.DeleteIcon(), func() { d.deleteKeyDialog(info) })
	deleteButton.Importance = widget.DangerImportance
	toolbar := container.NewHBox(exportPublic, exportPrivate, layout.NewSpacer(), deleteButton)

	expires := d.tr(textKeydetailsNever)
	if info.ExpiresAt != nil {
		expires = formatDate(*info.ExpiresAt)
	}
	facts := container.NewGridWithColumns(2,
		card(labeledValue(d.tr(textKeydetailsKeyID), info.KeyID), labeledValue(d.tr(textKeydetailsCreated), formatDate(info.CreatedAt))),
		card(labeledValue(d.tr(textKeydetailsAlgorithm), fmt.Sprintf("%s %d", info.Algorithm, info.Bits)), labeledValue(d.tr(textKeydetailsExpires), expires)),
	)

	fingerprintEntry := widget.NewEntry()
	fingerprintEntry.SetText(formatFingerprint(info.Fingerprint))
	fingerprintEntry.Disable()
	copyFingerprint := widget.NewButtonWithIcon(d.tr(textKeydetailsCopy), theme.ContentCopyIcon(), func() {
		d.window.Clipboard().SetContent(info.Fingerprint)
		d.setStatus(d.tr(textKeydetailsCopied))
	})
	compare := widget.NewButtonWithIcon(d.tr(textKeydetailsCompare), theme.SearchReplaceIcon(), func() { d.showFingerprintComparison(info) })
	showQR := widget.NewButtonWithIcon(d.tr(textFingerprintShowQR), theme.GridIcon(), func() { d.showFingerprintQRCode(info.Fingerprint) })
	readAloud := widget.NewButtonWithIcon(d.tr(textFingerprintReadAloud), theme.VolumeUpIcon(), func() { d.readFingerprintAloud(info.Fingerprint) })
	fingerprint := section(d.tr(textKeydetailsFingerprint), container.NewBorder(nil, nil, nil, container.NewHBox(copyFingerprint, compare, showQR, readAloud), fingerprintEntry))

	uids := container.NewVBox()
	for _, uid := range info.UserIDs {
		uids.Add(card(widget.NewLabel(uid)))
	}
	if len(info.UserIDs) == 0 {
		uids.Add(muted(d.tr(textKeydetailsNoIDs)))
	}

	trustSelect := widget.NewSelect([]string{
		d.tr(textTrustUnknown), d.tr(textTrustNever), d.tr(textTrustMarginal), d.tr(textTrustFull), d.tr(textTrustUltimate),
	}, func(value string) {
		if err := d.service.SetTrust(info.Fingerprint, trustFromLabel(language, value)); err != nil {
			dialog.ShowError(err, d.window)
			return
		}
		d.setStatus(d.tr(textKeydetailsTrustSaved))
	})
	trustSelect.SetSelected(trustLabel(language, info.Metadata.Trust))
	verified := widget.NewCheck(d.tr(textKeydetailsVerified), func(checked bool) {
		method := d.tr(textKeydetailsManual)
		if err := d.service.MarkVerified(info.Fingerprint, method, checked); err != nil {
			dialog.ShowError(err, d.window)
			return
		}
		d.setStatus(d.tr(textKeydetailsVerifySaved))
	})
	verified.SetChecked(info.Metadata.Verified)
	trust := section(d.tr(textKeydetailsLocalTrust), trustSelect, verified)

	statusItems := []fyne.CanvasObject{}
	if info.Revoked {
		statusItems = append(statusItems, statusBadge(d.tr(textKeydetailsRevoked), false))
	}
	if info.Expired {
		statusItems = append(statusItems, statusBadge(d.tr(textKeydetailsExpired), false))
	}
	if !info.Revoked && !info.Expired {
		statusItems = append(statusItems, statusBadge(d.tr(textKeydetailsUsable), true))
	}
	statusItems = append(statusItems,
		labeledValue(d.tr(textKeydetailsEncryption), d.boolText(info.CanEncrypt)),
		labeledValue(d.tr(textKeydetailsVerification), d.boolText(info.CanVerify)),
	)
	status := section(d.tr(textKeydetailsStatus), statusItems...)

	serverButton := widget.NewButtonWithIcon(d.tr(textKeydetailsPublish), theme.UploadIcon(), func() {
		d.runAsync(d.tr(textKeydetailsPublishing), func() error {
			return d.service.UploadToKeyserver(context.Background(), info.Fingerprint)
		}, func() { d.setStatus(d.tr(textKeydetailsSent)) })
	})
	refreshServerButton := widget.NewButtonWithIcon(d.tr(textKeydetailsRefresh), theme.ViewRefreshIcon(), func() {
		d.runAsync(d.tr(textKeydetailsRefreshing), func() error {
			_, err := d.service.RefreshFromKeyserver(context.Background(), info.Fingerprint)
			return err
		}, func() {
			_ = d.reloadKeys()
			d.showPage(pageKeyring)
			d.setStatus(d.tr(textKeydetailsRefreshed))
		})
	})
	expirationButton := widget.NewButtonWithIcon(d.tr(textKeydetailsEditExp), theme.DocumentCreateIcon(), func() {
		d.showEditExpiration(info)
	})
	if !info.IsPrivate || info.Revoked {
		expirationButton.Disable()
	}
	revocationButton := widget.NewButtonWithIcon(d.tr(textKeydetailsManageRev), theme.DocumentIcon(), func() { d.showManageRevocation(info) })
	if !info.IsPrivate {
		revocationButton.Disable()
	}
	paperBackupButton := widget.NewButtonWithIcon(d.tr(textKeydetailsPaperBackup), theme.DocumentPrintIcon(), func() { d.showPaperBackup(info) })
	if !info.IsPrivate {
		paperBackupButton.Disable()
	}
	revokeButton := widget.NewButtonWithIcon(d.tr(textKeydetailsRevoke), theme.WarningIcon(), func() { d.showRevokeKey(info) })
	revokeButton.Importance = widget.DangerImportance
	if !info.IsPrivate || info.Revoked {
		revokeButton.Disable()
	}
	actions := section(d.tr(textKeydetailsActions), container.NewVBox(
		container.NewHBox(serverButton, refreshServerButton),
		container.NewHBox(expirationButton, revocationButton),
		container.NewHBox(paperBackupButton),
		container.NewHBox(revokeButton),
	))

	content := container.NewVBox(
		container.NewPadded(title),
		toolbar,
		canvas.NewLine(theme.Color(theme.ColorNameSeparator)),
		facts,
		fingerprint,
		section(d.tr(textKeydetailsIdentities), uids),
		trust,
		status,
		actions,
		spacer(1, 24),
	)
	return container.NewVScroll(container.NewPadded(content))
}

func (d *Desktop) boolText(value bool) string {
	if value {
		return d.tr(textKeydetailsAvailable)
	}
	return d.tr(textKeydetailsUnavailable)
}

func (d *Desktop) showGenerateKey() {
	settings := d.service.Settings()
	name := widget.NewEntry()
	name.SetPlaceHolder(d.tr(textKeygenNameHelp))
	email := widget.NewEntry()
	email.SetPlaceHolder("name@example.com")
	comment := widget.NewEntry()
	comment.SetPlaceHolder(d.tr(textKeygenOptional))
	algorithm := widget.NewSelect(keyAlgorithmOptions(), nil)
	bits := widget.NewSelect(nil, nil)
	algorithm.OnChanged = func(value string) {
		setKeySizeOptions(bits, value, 0)
	}
	defaultAlgorithm := model.NormalizeDefaultKeyAlgorithm(settings.DefaultKeyAlgorithm)
	algorithm.SetSelected(defaultAlgorithm)
	setKeySizeOptions(bits, defaultAlgorithm, settings.DefaultKeyBits)
	expiry := widget.NewEntry()
	expiry.SetText(strconv.Itoa(settings.DefaultExpiryDays))
	passphrase := d.newSensitivePasswordEntry()
	passphrase.SetPlaceHolder(d.tr(textKeygenRecommended))
	confirm := d.newSensitivePasswordEntry()
	confirm.SetPlaceHolder(d.tr(textKeygenRepeat))
	remember := widget.NewCheck(d.tr(textKeygenStoreVault), nil)
	remember.SetChecked(settings.RememberPassphrases)
	strength := muted(d.tr(textKeygenStrengthHelp))
	passphrase.OnChanged = func(value string) {
		switch {
		case len(value) == 0:
			strength.SetText(d.tr(textKeygenNoPassphrase))
		case len(value) < 12:
			strength.SetText(d.tr(textKeygenShort))
		case len(value) < 20:
			strength.SetText(d.tr(textKeygenReasonable))
		default:
			strength.SetText(d.tr(textKeygenLong))
		}
	}
	form := widget.NewForm(
		widget.NewFormItem(d.tr(textKeygenName), name),
		widget.NewFormItem(d.tr(textKeygenEmail), email),
		widget.NewFormItem(d.tr(textKeygenComment), comment),
		widget.NewFormItem(d.tr(textKeygenAlgorithm), algorithm),
		widget.NewFormItem(d.tr(textKeygenKeySize), bits),
		widget.NewFormItem(d.tr(textKeygenExpiration), expiry),
		widget.NewFormItem(d.tr(textKeygenPassphrase), passphrase),
		widget.NewFormItem(d.tr(textKeygenConfirm), confirm),
	)
	content := container.NewVBox(form, strength, remember)
	prompt := dialog.NewCustomConfirm(d.tr(textKeygenTitle), d.tr(textKeygenGenerate), d.tr(textSettingsCancel), content, func(ok bool) {
		if !ok {
			return
		}
		if passphrase.Text != confirm.Text {
			dialog.ShowError(errors.New(d.tr(textKeygenErrMismatch)), d.window)
			return
		}
		keyBits, _ := strconv.Atoi(bits.Selected)
		expiryDays, err := strconv.Atoi(strings.TrimSpace(expiry.Text))
		if err != nil || expiryDays < 0 {
			dialog.ShowError(errors.New(d.tr(textKeygenErrExpiration)), d.window)
			return
		}
		req := model.KeyGenerationRequest{
			Algorithm:      algorithm.Selected,
			Name:           name.Text,
			Email:          email.Text,
			Comment:        comment.Text,
			Bits:           keyBits,
			ExpiryDays:     expiryDays,
			Passphrase:     []byte(passphrase.Text),
			RememberSecret: remember.Checked,
		}
		passphrase.SetText("")
		confirm.SetText("")
		d.runAsync(d.tr(textKeygenGenerating), func() error {
			_, err := d.service.GenerateKey(req)
			return err
		}, func() {
			_ = d.reloadKeys()
			d.showPage(pageKeyring)
			d.setStatus(d.tr(textKeygenCreated))
		})
	}, d.window)
	prompt.Resize(fyne.NewSize(620, 600))
	prompt.Show()
}

func (d *Desktop) importKeyDialog() {
	dialog.NewFileOpen(func(reader fyne.URIReadCloser, err error) {
		if err != nil {
			dialog.ShowError(err, d.window)
			return
		}
		if reader == nil {
			return
		}
		defer reader.Close()
		data, err := io.ReadAll(io.LimitReader(reader, 64<<20))
		if err != nil {
			dialog.ShowError(err, d.window)
			return
		}
		d.runAsync("Importing key...", func() error {
			_, err := d.service.Import(data)
			return err
		}, func() {
			_ = d.reloadKeys()
			d.showPage(pageKeyring)
			d.setStatus("Key imported")
		})
	}, d.window).Show()
}

func (d *Desktop) exportKeyDialog(info model.KeyInfo, private bool) {
	if private && !info.IsPrivate {
		dialog.ShowError(model.ErrNoPrivateKey, d.window)
		return
	}
	d.showExportOptions(info, private)
}

func (d *Desktop) showExportOptions(info model.KeyInfo, private bool) {
	armoredFormat := d.tr(textKeyExportFormatArmor)
	binaryFormat := d.tr(textKeyExportFormatBinary)

	format := widget.NewRadioGroup([]string{armoredFormat, binaryFormat}, nil)
	format.Horizontal = true
	format.SetSelected(armoredFormat)

	items := []fyne.CanvasObject{format}
	if private {
		items = append([]fyne.CanvasObject{muted(d.tr(textKeyExportPrivateWarning))}, items...)
	}
	title := d.tr(textKeyExportPublicTitle)
	if private {
		title = d.tr(textKeyExportSecretTitle)
	}
	dialog.ShowCustomConfirm(title, d.tr(textKeyExportAction), d.tr(textActionCancel), container.NewVBox(items...), func(ok bool) {
		if !ok {
			return
		}
		d.saveExport(info, private, format.Selected == armoredFormat)
	}, d.window)
}

func (d *Desktop) saveExport(info model.KeyInfo, private bool, armored bool) {
	dialogue := dialog.NewFileSave(func(writer fyne.URIWriteCloser, err error) {
		if err != nil {
			dialog.ShowError(err, d.window)
			return
		}
		if writer == nil {
			return
		}
		data, err := d.service.ExportKey(model.KeyExportRequest{
			Fingerprint:      info.Fingerprint,
			IncludeSecretKey: private,
			Armor:            armored,
		})
		if err == nil {
			mode := os.FileMode(0o644)
			if private {
				mode = 0o600
			}
			err = writeURI(writer, data, mode)
		} else {
			_ = writer.Close()
		}
		if err != nil {
			dialog.ShowError(err, d.window)
			return
		}
		d.setStatus("Key exported")
	}, d.window)
	suffix := "-public.asc"
	if private {
		suffix = "-secret.asc"
	}
	if !armored {
		suffix = "-public.gpg"
		if private {
			suffix = "-secret.gpg"
		}
	}
	dialogue.SetFileName(info.ShortKeyID + suffix)
	dialogue.Show()
}

func (d *Desktop) deleteKeyDialog(info model.KeyInfo) {
	perform := func() {
		if err := d.service.DeleteKey(info.Fingerprint); err != nil {
			dialog.ShowError(err, d.window)
			return
		}
		_ = d.reloadKeys()
		d.showPage(pageKeyring)
		d.setStatus(d.tr(textKeyDeleteStatus))
	}
	if d.service.Settings().ConfirmBeforeDelete {
		message := widget.NewLabel(fmt.Sprintf(d.tr(textKeyDeleteConfirm), info.PrimaryIdentity()))
		message.Wrapping = fyne.TextWrapWord
		dialog.NewCustomConfirm(d.tr(textKeyDeleteTitle), d.tr(textKeydetailsDelete), d.tr(textActionCancel), container.NewPadded(message), func(ok bool) {
			if ok {
				perform()
			}
		}, d.window).Show()
		return
	}
	perform()
}

func (d *Desktop) showFingerprintComparison(info model.KeyInfo) {
	entry := widget.NewEntry()
	entry.SetPlaceHolder(d.tr(textFingerprintPlaceholder))
	result := muted(d.tr(textFingerprintHelp))
	compare := func() {
		expected := strings.ReplaceAll(strings.ToUpper(info.Fingerprint), " ", "")
		actual := strings.ReplaceAll(strings.ToUpper(entry.Text), " ", "")
		if actual == "" {
			result.SetText(d.tr(textFingerprintEnter))
			return
		}
		if actual == expected {
			result.SetText(d.tr(textFingerprintExact))
			_ = d.service.MarkVerified(info.Fingerprint, "manual comparison", true)
		} else {
			result.SetText(d.tr(textFingerprintMismatch))
		}
	}
	entry.OnChanged = func(string) { compare() }
	content := container.NewVBox(
		widget.NewLabel(d.tr(textFingerprintLocal)),
		card(widget.NewLabel(formatFingerprint(info.Fingerprint))),
		widget.NewLabel(d.tr(textFingerprintExternal)), entry, result,
	)
	prompt := dialog.NewCustom(d.tr(textFingerprintTitle), d.tr(textAboutClose), content, d.window)
	prompt.Resize(fyne.NewSize(620, 360))
	prompt.Show()
}

func (d *Desktop) showRevokeKey(info model.KeyInfo) {
	reasonOptions := revocationReasonOptions(d.service.Settings().Language)
	reason := widget.NewSelect(reasonOptions, nil)
	reason.SetSelected(reasonOptions[0])
	details := widget.NewMultiLineEntry()
	details.SetPlaceHolder(d.tr(textRevocationOptional))
	passphrase := d.newSensitivePasswordEntry()
	content := container.NewVBox(
		widget.NewLabel(d.tr(textRevocationWarning)),
		widget.NewForm(
			widget.NewFormItem(d.tr(textRevocationReason), reason),
			widget.NewFormItem(d.tr(textRevocationDescription), details),
			widget.NewFormItem(d.tr(textRevocationPassphrase), passphrase),
		),
	)
	prompt := dialog.NewCustomConfirm(d.tr(textRevocationTitle), d.tr(textRevocationAction), d.tr(textActionCancel), content, func(ok bool) {
		if !ok {
			return
		}
		code := revocationReasonFromLabel(reason.Selected)
		secret := []byte(passphrase.Text)
		description := details.Text
		passphrase.SetText("")
		d.runAsync(d.tr(textRevocationRunning), func() error {
			return d.service.RevokeKey(info.Fingerprint, secret, code, description)
		}, func() {
			_ = d.reloadKeys()
			d.showPage(pageKeyring)
			d.setStatus(d.tr(textRevocationStatus))
		})
	}, d.window)
	prompt.Resize(fyne.NewSize(560, 360))
	prompt.Show()
}

func revocationReasonOptions(language string) []string {
	return []string{
		localize(language, textRevocationReasonNone),
		localize(language, textRevocationReasonSuper),
		localize(language, textRevocationReasonComp),
		localize(language, textRevocationReasonRetired),
	}
}

func revocationReasonFromLabel(label string) packet.ReasonForRevocation {
	switch label {
	case "Superseded", localize("pt-BR", textRevocationReasonSuper):
		return packet.KeySuperseded
	case "Compromised", localize("pt-BR", textRevocationReasonComp):
		return packet.KeyCompromised
	case "Retired", localize("pt-BR", textRevocationReasonRetired):
		return packet.KeyRetired
	default:
		return packet.NoReason
	}
}

func (d *Desktop) showManageRevocation(info model.KeyInfo) {
	reasonOptions := revocationReasonOptions(d.service.Settings().Language)
	reason := widget.NewSelect(reasonOptions, nil)
	reason.SetSelected(reasonOptions[0])
	details := widget.NewMultiLineEntry()
	details.SetPlaceHolder(d.tr(textRevocationOptional))
	passphrase := d.newSensitivePasswordEntry()
	passphrase.SetPlaceHolder(d.tr(textRevocationPassphrase))

	generateButton := widget.NewButtonWithIcon(d.tr(textRevocationGenerateCert), theme.DocumentCreateIcon(), nil)
	applyButton := widget.NewButtonWithIcon(d.tr(textRevocationApplyCert), theme.FolderOpenIcon(), nil)
	if info.Revoked {
		generateButton.Disable()
		applyButton.Disable()
	}

	generateButton.OnTapped = func() {
		if info.Revoked {
			dialog.ShowError(errors.New("key is already revoked"), d.window)
			return
		}
		secret := []byte(passphrase.Text)
		description := details.Text
		code := revocationReasonFromLabel(reason.Selected)
		passphrase.SetText("")
		save := dialog.NewFileSave(func(writer fyne.URIWriteCloser, err error) {
			if err != nil {
				dialog.ShowError(err, d.window)
				return
			}
			if writer == nil {
				return
			}
			certificate, err := d.service.GenerateRevocationCertificate(info.Fingerprint, secret, code, description)
			if err == nil {
				err = writeURI(writer, certificate, 0o600)
			} else {
				_ = writer.Close()
			}
			if err != nil {
				dialog.ShowError(err, d.window)
				return
			}
			d.setStatus("Revocation certificate saved")
		}, d.window)
		save.SetFileName(info.ShortKeyID + "-revocation.asc")
		save.Show()
	}

	applyButton.OnTapped = func() {
		dialog.NewFileOpen(func(reader fyne.URIReadCloser, err error) {
			if err != nil {
				dialog.ShowError(err, d.window)
				return
			}
			if reader == nil {
				return
			}
			certificate, err := io.ReadAll(io.LimitReader(reader, 64<<20))
			_ = reader.Close()
			if err != nil {
				dialog.ShowError(err, d.window)
				return
			}
			dialog.ShowConfirm("Apply revocation certificate", "This will permanently revoke the selected key.", func(ok bool) {
				if !ok {
					return
				}
				d.runAsync("Applying revocation certificate...", func() error {
					_, err := d.service.ApplyRevocationCertificate(info.Fingerprint, certificate)
					return err
				}, func() {
					_ = d.reloadKeys()
					d.showPage(pageKeyring)
					d.setStatus("Revocation certificate applied")
				})
			}, d.window)
		}, d.window).Show()
	}

	content := container.NewVBox(
		widget.NewForm(
			widget.NewFormItem(d.tr(textRevocationReason), reason),
			widget.NewFormItem(d.tr(textRevocationDescription), details),
			widget.NewFormItem(d.tr(textRevocationPassphrase), passphrase),
		),
		container.NewHBox(generateButton, applyButton),
	)
	prompt := dialog.NewCustom(d.tr(textRevocationManageTitle), d.tr(textAboutClose), content, d.window)
	prompt.Resize(fyne.NewSize(620, 420))
	prompt.Show()
}

func (d *Desktop) showEditExpiration(info model.KeyInfo) {
	date := widget.NewEntry()
	date.SetPlaceHolder("YYYY-MM-DD")
	never := widget.NewCheck(d.tr(textExpirationNever), func(checked bool) {
		if checked {
			date.Disable()
		} else {
			date.Enable()
		}
	})
	if info.ExpiresAt != nil {
		date.SetText(info.ExpiresAt.Local().Format("2006-01-02"))
	} else {
		never.SetChecked(true)
		date.Disable()
	}
	content := container.NewVBox(widget.NewForm(widget.NewFormItem(d.tr(textExpirationDate), date)), never)
	prompt := dialog.NewCustomConfirm(d.tr(textExpirationTitle), d.tr(textSettingsSave), d.tr(textActionCancel), content, func(ok bool) {
		if !ok {
			return
		}
		var expiresAt *time.Time
		if !never.Checked {
			parsed, err := time.ParseInLocation("2006-01-02", strings.TrimSpace(date.Text), time.Local)
			if err != nil {
				dialog.ShowError(errors.New("date must be YYYY-MM-DD"), d.window)
				return
			}
			expiresAt = &parsed
		}
		d.runPassphraseAware("Updating expiration...", func(_ string, passphrase []byte) error {
			_, err := d.service.SetKeyExpiration(info.Fingerprint, passphrase, expiresAt)
			return err
		}, func() {
			_ = d.reloadKeys()
			d.showPage(pageKeyring)
			d.setStatus("Expiration updated")
		})
	}, d.window)
	prompt.Resize(fyne.NewSize(460, 240))
	prompt.Show()
}

func (d *Desktop) showBackup() {
	encryptBackup := widget.NewCheck(d.tr(textBackupEncrypt), nil)
	password := d.newSensitivePasswordEntry()
	confirm := d.newSensitivePasswordEntry()
	plainWarning := muted(d.tr(textBackupPlainWarning))
	updateEncryptionFields := func(encrypted bool) {
		if encrypted {
			password.Enable()
			confirm.Enable()
			plainWarning.Hide()
			return
		}
		password.Disable()
		confirm.Disable()
		plainWarning.Show()
	}
	encryptBackup.OnChanged = updateEncryptionFields
	encryptBackup.SetChecked(true)
	updateEncryptionFields(true)
	form := widget.NewForm(
		widget.NewFormItem(d.tr(textBackupPassword), password),
		widget.NewFormItem(d.tr(textBackupConfirm), confirm),
	)
	content := container.NewVBox(encryptBackup, form, plainWarning)
	prompt := dialog.NewCustomConfirm(d.tr(textBackupTitle), d.tr(textBackupContinue), d.tr(textActionCancel), content, func(ok bool) {
		if !ok {
			return
		}
		useEncryption := encryptBackup.Checked
		if useEncryption && password.Text != confirm.Text {
			dialog.ShowError(errors.New(d.tr(textBackupMismatch)), d.window)
			return
		}
		secret := append([]byte(nil), []byte(password.Text)...)
		password.SetText("")
		confirm.SetText("")
		var archive []byte
		d.runAsync(d.tr(textBackupCreating), func() error {
			var err error
			if useEncryption {
				archive, err = d.service.CreateBackup(secret)
			} else {
				archive, err = d.service.CreateUnencryptedBackup()
			}
			return err
		}, func() {
			save := dialog.NewFileSave(func(writer fyne.URIWriteCloser, err error) {
				if err != nil {
					dialog.ShowError(err, d.window)
					return
				}
				if writer == nil {
					return
				}
				if err := writeURI(writer, archive, 0o600); err != nil {
					dialog.ShowError(err, d.window)
					return
				}
				if err := d.markBackupCreated(); err != nil {
					dialog.ShowError(fmt.Errorf("backup saved, but the reminder could not be updated: %w", err), d.window)
					return
				}
				d.setStatus(d.tr(textBackupCreated))
			}, d.window)
			save.SetFileName("pgp-client-" + time.Now().Format("20060102") + ".pgpbackup")
			save.Show()
		})
	}, d.window)
	prompt.Resize(fyne.NewSize(520, 300))
	prompt.Show()
}

func (d *Desktop) showRestore() {
	dialog.NewFileOpen(func(reader fyne.URIReadCloser, err error) {
		if err != nil {
			dialog.ShowError(err, d.window)
			return
		}
		if reader == nil {
			return
		}
		archive, err := io.ReadAll(io.LimitReader(reader, 512<<20))
		_ = reader.Close()
		if err != nil {
			dialog.ShowError(err, d.window)
			return
		}
		password := d.newSensitivePasswordEntry()
		restoreSettings := widget.NewCheck("Also restore preferences", nil)
		content := container.NewVBox(password, restoreSettings)
		prompt := dialog.NewCustomConfirm("Restore backup", "Restore", "Cancel", content, func(ok bool) {
			if !ok {
				return
			}
			secret := []byte(password.Text)
			includeSettings := restoreSettings.Checked
			password.SetText("")
			d.runAsync("Restoring backup...", func() error {
				_, err := d.service.RestoreBackup(archive, secret, includeSettings)
				return err
			}, func() {
				_ = d.reloadKeys()
				d.updateBackupReminderSchedule()
				d.showPage(pageKeyring)
				d.setStatus("Backup restored")
			})
		}, d.window)
		prompt.Show()
	}, d.window).Show()
}

func (d *Desktop) showKeyserverSearch() {
	settings := d.service.Settings()
	serverSelect := widget.NewSelect(keyserverSelectOptions(settings.EnabledKeyservers, settings.DefaultKeyserver), nil)
	selectedServer := model.NormalizeKeyserverURL(settings.DefaultKeyserver)
	if selectedServer == "" {
		selectedServer = model.PreferredDefaultKeyserver(settings.EnabledKeyservers)
	}
	serverSelect.SetSelected(selectedServer)
	query := widget.NewEntry()
	query.SetPlaceHolder(d.tr(textKeyserverQuery))
	results := []model.KeyserverResult{}
	list := widget.NewList(
		func() int { return len(results) },
		func() fyne.CanvasObject {
			return container.NewVBox(
				widget.NewLabelWithStyle(d.tr(textKeyserverIdentity), fyne.TextAlignLeading, fyne.TextStyle{Bold: true}),
				muted(d.tr(textKeydetailsKeyID)),
				canvas.NewLine(theme.Color(theme.ColorNameSeparator)),
			)
		},
		func(id widget.ListItemID, object fyne.CanvasObject) {
			if id < 0 || id >= len(results) {
				return
			}
			result := results[id]
			box := object.(*fyne.Container)
			identity := d.tr(textKeyserverNoIdentity)
			if len(result.UserIDs) > 0 {
				identity = result.UserIDs[0]
			}
			box.Objects[0].(*widget.Label).SetText(identity)
			box.Objects[1].(*widget.Label).SetText(fmt.Sprintf("%s · %s %d", result.KeyID, result.Algorithm, result.Bits))
		},
	)
	selected := -1
	list.OnSelected = func(id widget.ListItemID) { selected = id }
	searchButton := widget.NewButtonWithIcon(d.tr(textKeyserverSearch), theme.SearchIcon(), func() {
		searchTerm := query.Text
		keyserverURL := serverSelect.Selected
		d.runAsync(d.tr(textKeyserverQuerying), func() error {
			var err error
			results, err = d.service.SearchKeyserverAt(context.Background(), keyserverURL, searchTerm)
			return err
		}, func() {
			list.Refresh()
			d.setStatus(fmt.Sprintf(d.tr(textKeyserverResultsFormat), len(results)))
		})
	})
	query.OnSubmitted = func(string) { searchButton.OnTapped() }
	importButton := widget.NewButtonWithIcon(d.tr(textKeyserverImportSelected), theme.DownloadIcon(), func() {
		if selected < 0 || selected >= len(results) {
			dialog.ShowError(errors.New(d.tr(textKeyserverSelectResult)), d.window)
			return
		}
		identifier := results[selected].Fingerprint
		if identifier == "" {
			identifier = results[selected].KeyID
		}
		expectedFingerprint := results[selected].Fingerprint
		keyserverURL := serverSelect.Selected
		d.runAsync(d.tr(textKeyserverDownloading), func() error {
			var err error
			if expectedFingerprint != "" {
				_, err = d.service.ImportFromKeyserverAtMatching(context.Background(), keyserverURL, identifier, expectedFingerprint)
			} else {
				_, err = d.service.ImportFromKeyserverAt(context.Background(), keyserverURL, identifier)
			}
			return err
		}, func() {
			_ = d.reloadKeys()
			d.setStatus(d.tr(textKeyserverImported))
		})
	})
	toolbar := container.NewVBox(
		widget.NewForm(widget.NewFormItem(d.tr(textKeyserverServer), serverSelect)),
		container.NewBorder(nil, nil, nil, searchButton, query),
	)
	content := container.NewBorder(
		toolbar,
		importButton, nil, nil,
		list,
	)
	sizedContent := container.NewStack(spacer(720, 520), content)
	dialog.NewCustom(d.tr(textKeyserverTitle), d.tr(textAboutClose), sizedContent, d.window).Show()
}
