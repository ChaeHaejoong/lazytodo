package main

import (
	"context"
	"encoding/json"
	"fmt"
	"os/exec"
	"strings"
	"time"

	"charm.land/bubbles/v2/textinput"
	tea "charm.land/bubbletea/v2"
)

type inputCommand string

func (c *inputCommand) UnmarshalJSON(data []byte) error {
	var script string
	if err := json.Unmarshal(data, &script); err == nil {
		*c = inputCommand(script)
		return nil
	}

	var legacy struct {
		Executable string
		Args       []string
	}
	if err := json.Unmarshal(data, &legacy); err != nil {
		return err
	}
	if legacy.Executable == "" {
		*c = ""
		return nil
	}
	words := append([]string{legacy.Executable}, legacy.Args...)
	for i, word := range words {
		words[i] = "'" + strings.ReplaceAll(word, "'", "'\"'\"'") + "'"
	}
	*c = inputCommand(strings.Join(words, " "))
	return nil
}

type configuration struct {
	Insert inputCommand `json:"insert"`
	Normal inputCommand `json:"normal"`
}

type inputSettings struct {
	fields          [2]textinput.Model
	field           int
	previousMessage string
	previousHelp    []binding
	previousHelpRow int
}

func newInputSettings(config configuration) *inputSettings {
	settings := &inputSettings{}
	for i, command := range []inputCommand{config.Insert, config.Normal} {
		settings.fields[i] = textinput.New()
		settings.fields[i].Prompt = ""
		settings.fields[i].SetValue(string(command))
	}
	return settings
}

func (s *inputSettings) nextField() tea.Cmd {
	editing := s.fields[s.field].Focused()
	s.fields[s.field].Blur()
	s.field = (s.field + 1) % len(s.fields)
	if editing {
		return s.fields[s.field].Focus()
	}
	return nil
}

func (m *model) settingsKey(msg tea.KeyPressMsg) tea.Cmd {
	settings := m.settings
	input := &settings.fields[settings.field]
	switch msg.String() {
	case "tab":
		return settings.nextField()
	case "shift+tab":
		return nil
	case "esc":
		return m.saveSettings(!input.Focused())
	}
	if input.Focused() {
		return m.updateInput(msg)
	}
	switch msg.String() {
	case "i":
		return input.Focus()
	case "enter":
		return m.saveSettings(true)
	}
	return nil
}

func (m *model) saveSettings(closeModal bool) tea.Cmd {
	settings := m.settings
	config := configuration{
		Insert: inputCommand(settings.fields[0].Value()),
		Normal: inputCommand(settings.fields[1].Value()),
	}
	if err := writeJSON(m.configPath, config); err != nil {
		m.message = "Could not save settings: " + err.Error()
		return nil
	}
	m.config = config
	if closeModal {
		m.settings = nil
		m.message, m.help, m.helpRow = settings.previousMessage, settings.previousHelp, settings.previousHelpRow
	} else {
		settings.fields[settings.field].Blur()
	}
	return nil
}

func (m *model) runInputCommand(insert bool) {
	command, mode := m.config.Normal, "Normal"
	if insert {
		command, mode = m.config.Insert, "Insert"
	}
	if strings.TrimSpace(string(command)) == "" {
		return
	}
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	if err := exec.CommandContext(ctx, "sh", "-c", string(command)).Run(); err != nil {
		if ctx.Err() != nil {
			err = ctx.Err()
		}
		m.message = fmt.Sprintf("%s mode command failed: %s", mode, err)
	}
}
