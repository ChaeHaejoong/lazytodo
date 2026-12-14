package main

import (
	"slices"
	"strings"
	"time"

	"charm.land/bubbles/v2/textinput"
	tea "charm.land/bubbletea/v2"
)

func (f *addForm) prepare(step int, insert bool) tea.Cmd {
	if f.visited[f.step] {
		for i := range f.fields {
			f.drafts[f.step][i] = f.fields[i].Value()
		}
	}
	f.step, f.field = step, 0
	for i := range f.fields {
		f.fields[i] = textinput.New()
		f.fields[i].Prompt = ""
	}
	if f.visited[step] {
		for i := range f.fields {
			f.fields[i].SetValue(f.drafts[step][i])
		}
	} else if step == 0 {
		f.note.Prompt = ""
		f.note.ShowLineNumbers = false
		f.note.CharLimit = 0
		f.note.SetHeight(4)
		f.fields[0].SetValue(f.item.Title)
		f.note.SetValue(f.item.Memo)
	} else if f.item.ID != 0 {
		value := f.item.End
		if step == 1 {
			value = f.item.Start
		}
		f.fields[0].SetValue(value.Date)
		f.fields[1].SetValue(value.Clock)
	} else if insert {
		now := time.Now()
		f.fields[0].SetValue(now.Format(dateLayout))
		if step == 1 {
			f.fields[1].SetValue(now.Format(clockLayout))
		}
	}
	f.visited[step] = true
	return f.focus(0, insert)
}

func (m *model) saveTodo(item todo) {
	items := slices.Clone(m.items)
	if item.ID == 0 {
		item.ID = 1
		for _, existing := range items {
			item.ID = max(item.ID, existing.ID+1)
		}
		items = append(items, item)
	} else {
		index := slices.IndexFunc(items, func(existing todo) bool { return existing.ID == item.ID })
		if index < 0 {
			m.message = "Todo no longer exists"
			return
		}
		items[index] = item
	}
	if m.change(items) {
		m.form = nil
		m.setCursor(m.focus, item.ID)
	}
}

func (f *addForm) focus(field int, insert bool) tea.Cmd {
	f.field = field
	for i := range f.fields {
		f.fields[i].Blur()
	}
	f.note.Blur()
	if !insert {
		return nil
	}
	if f.step == 0 && field == 1 {
		return f.note.Focus()
	}
	return f.fields[field].Focus()
}

func (m *model) updateInput(msg tea.Msg) tea.Cmd {
	if !m.insertMode() {
		return nil
	}
	var cmd tea.Cmd
	switch {
	case m.settings != nil:
		input := &m.settings.fields[m.settings.field]
		*input, cmd = input.Update(msg)
	case m.editor != nil:
		*m.editor, cmd = m.editor.Update(msg)
	case m.form != nil && m.form.step == 0 && m.form.field == 1:
		m.form.note, cmd = m.form.note.Update(msg)
	case m.form != nil:
		input := &m.form.fields[m.form.field]
		*input, cmd = input.Update(msg)
	}
	return cmd
}

func (m *model) formKey(msg tea.KeyPressMsg) tea.Cmd {
	f := m.form
	insert := m.insertMode()
	key := msg.String()
	if msg.Code == tea.KeyEnter {
		key = msg.Keystroke()
	}
	switch key {
	case "tab":
		return f.focus(1-f.field, insert)
	case "shift+tab":
		return nil
	case "backspace":
		if !insert && f.step > 0 {
			return f.prepare(f.step-1, false)
		}
	case "enter":
		if insert && f.step == 0 && f.field == 1 {
			return m.updateInput(msg)
		}
		return nil
	case "shift+enter":
		if f.step == 0 {
			title := strings.TrimSpace(f.fields[0].Value())
			if title == "" {
				m.message = "Enter a title to continue"
				return f.focus(0, insert)
			}
			f.item.Title, f.item.Memo = title, f.note.Value()
			return f.prepare(1, insert)
		}
		value, field, err := parseSchedule(f.fields[0].Value(), f.fields[1].Value(), time.Now())
		if err != nil {
			m.message = err.Error()
			return f.focus(field, insert)
		}
		if f.step == 1 {
			f.item.Start = value
			return f.prepare(2, insert)
		}
		if value.before(f.item.Start) {
			m.message = "End must be on or after start"
			if value.Date == f.item.Start.Date {
				return f.focus(1, insert)
			}
			return f.focus(0, insert)
		}
		f.item.End = value
		m.saveTodo(f.item)
		return nil
	case "esc":
		if insert {
			return f.focus(f.field, false)
		}
		m.form = nil
		return nil
	case "i":
		if !insert {
			return f.focus(f.field, true)
		}
	}
	return m.updateInput(msg)
}

func (m *model) insertMode() bool {
	return m.message == "" && m.help == nil && m.editing()
}

func (m *model) editing() bool {
	if m.settings != nil {
		return m.settings.fields[m.settings.field].Focused()
	}
	return m.editor != nil || m.form != nil &&
		(m.form.note.Focused() || m.form.fields[m.form.field].Focused())
}
