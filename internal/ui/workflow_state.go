package ui

import (
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/widget"

	"github.com/ThalesMMS/PGP-Client-go/internal/model"
)

type workflowSessionState struct {
	Encrypt encryptWorkflowState
	Decrypt decryptWorkflowState
	Sign    signWorkflowState
	Verify  verifyWorkflowState
}

func newWorkflowSessionState(settings model.Settings) workflowSessionState {
	return workflowSessionState{
		Encrypt: encryptWorkflowState{
			TextCompress: true,
			FileArmor:    settings.DefaultArmor,
			FileCompress: true,
		},
		Sign: signWorkflowState{
			TextMode:  model.SignatureDetached,
			FileMode:  model.SignatureDetached,
			FileArmor: true,
		},
		Verify: verifyWorkflowState{
			TextMode: model.SignatureDetached,
			FileMode: model.SignatureDetached,
		},
	}
}

type encryptWorkflowState struct {
	TabIndex          int
	TextInput         string
	TextOutput        string
	TextRecipientKeys []string
	TextSignerKey     string
	TextUsePassword   bool
	TextCompress      bool
	FileInputPath     string
	FileInputPaths    []string
	FileOutputPath    string
	FileRecipientKeys []string
	FileSignerKey     string
	FileUsePassword   bool
	FileArmor         bool
	FileCompress      bool
}

type decryptWorkflowState struct {
	TabIndex       int
	TextInput      string
	TextOutput     string
	FileInputPath  string
	FileInputPaths []string
	FileOutputPath string
}

type signWorkflowState struct {
	TabIndex       int
	TextInput      string
	TextOutput     string
	TextSignerKey  string
	TextMode       model.SignatureMode
	FileInputPath  string
	FileOutputPath string
	FileSignerKey  string
	FileMode       model.SignatureMode
	FileArmor      bool
}

type verifyWorkflowState struct {
	TabIndex          int
	DataText          string
	SignatureText     string
	TextOutput        string
	TextMode          model.SignatureMode
	FileDataPath      string
	FileSignaturePath string
	FileOutputPath    string
	FileMode          model.SignatureMode
}

func bindEntryText(entry *widget.Entry, value *string) {
	entry.SetText(*value)
	entry.OnChanged = func(text string) {
		*value = text
	}
}

func bindCheckValue(check *widget.Check, value *bool, after func(bool)) {
	check.SetChecked(*value)
	check.OnChanged = func(checked bool) {
		*value = checked
		if after != nil {
			after(checked)
		}
	}
	if after != nil {
		after(check.Checked)
	}
}

func bindCheckGroupFingerprints(group *widget.CheckGroup, lookup map[string]string, value *[]string) {
	selected := labelsForFingerprints(group.Options, lookup, *value)
	group.SetSelected(selected)
	*value = fingerprintsForLabels(selected, lookup)
	group.OnChanged = func(labels []string) {
		*value = fingerprintsForLabels(labels, lookup)
	}
}

func bindSelectFingerprint(selectWidget *widget.Select, lookup map[string]string, value *string) {
	if label := labelForFingerprint(selectWidget.Options, lookup, *value); label != "" {
		selectWidget.SetSelected(label)
	}
	if fingerprint := lookup[selectWidget.Selected]; fingerprint != "" || selectWidget.Selected != "" {
		*value = fingerprint
	}
	selectWidget.OnChanged = func(label string) {
		*value = lookup[label]
	}
}

func bindSignatureMode(selectWidget *widget.Select, lookup map[string]model.SignatureMode, value *model.SignatureMode, after func(string)) {
	if *value == "" {
		*value = model.SignatureDetached
	}
	for _, label := range selectWidget.Options {
		if lookup[label] == *value {
			selectWidget.SetSelected(label)
			break
		}
	}
	selectWidget.OnChanged = func(label string) {
		*value = lookup[label]
		if after != nil {
			after(label)
		}
	}
	if after != nil {
		after(selectWidget.Selected)
	}
}

func labelsForFingerprints(options []string, lookup map[string]string, fingerprints []string) []string {
	wanted := make(map[string]struct{}, len(fingerprints))
	for _, fingerprint := range fingerprints {
		if fingerprint != "" {
			wanted[fingerprint] = struct{}{}
		}
	}
	labels := make([]string, 0, len(wanted))
	for _, label := range options {
		if _, ok := wanted[lookup[label]]; ok {
			labels = append(labels, label)
		}
	}
	return labels
}

func fingerprintsForLabels(labels []string, lookup map[string]string) []string {
	fingerprints := make([]string, 0, len(labels))
	for _, label := range labels {
		if fingerprint := lookup[label]; fingerprint != "" {
			fingerprints = append(fingerprints, fingerprint)
		}
	}
	return fingerprints
}

func labelForFingerprint(options []string, lookup map[string]string, fingerprint string) string {
	for _, label := range options {
		if lookup[label] == fingerprint {
			return label
		}
	}
	return ""
}

func (s *workflowSessionState) tabIndex(page pageID) *int {
	switch page {
	case pageEncrypt:
		return &s.Encrypt.TabIndex
	case pageDecrypt:
		return &s.Decrypt.TabIndex
	case pageSign:
		return &s.Sign.TabIndex
	case pageVerify:
		return &s.Verify.TabIndex
	default:
		return nil
	}
}

func (d *Desktop) buildWorkflowTabs(page pageID, hasPendingFile bool, message, file *container.TabItem) *container.AppTabs {
	tabs := container.NewAppTabs(message, file)
	tabs.SetTabLocation(container.TabLocationTop)
	tabIndex := d.workflow.tabIndex(page)
	if tabIndex == nil {
		return tabs
	}
	tabs.OnSelected = func(item *container.TabItem) {
		if item == file {
			*tabIndex = 1
			return
		}
		*tabIndex = 0
	}
	selected := *tabIndex
	if hasPendingFile {
		selected = 1
		*tabIndex = 1
	}
	if selected == 1 {
		tabs.Select(file)
	}
	return tabs
}
