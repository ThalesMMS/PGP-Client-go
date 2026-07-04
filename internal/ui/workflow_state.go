package ui

import (
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/widget"
)

type workflowSessionState struct {
	Encrypt encryptWorkflowState
	Decrypt decryptWorkflowState
	Sign    signWorkflowState
	Verify  verifyWorkflowState
}

type encryptWorkflowState struct {
	TabIndex       int
	TextInput      string
	TextOutput     string
	FileInputPath  string
	FileOutputPath string
}

type decryptWorkflowState struct {
	TabIndex       int
	TextInput      string
	TextOutput     string
	FileInputPath  string
	FileOutputPath string
}

type signWorkflowState struct {
	TabIndex       int
	TextInput      string
	TextOutput     string
	FileInputPath  string
	FileOutputPath string
}

type verifyWorkflowState struct {
	TabIndex          int
	DataText          string
	SignatureText     string
	TextOutput        string
	FileDataPath      string
	FileSignaturePath string
	FileOutputPath    string
}

func bindEntryText(entry *widget.Entry, value *string) {
	entry.SetText(*value)
	entry.OnChanged = func(text string) {
		*value = text
	}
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
