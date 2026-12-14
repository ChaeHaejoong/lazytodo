package main

import (
	"slices"
	"strings"
	"time"

	"charm.land/bubbles/v2/textarea"
	"charm.land/bubbles/v2/textinput"
	tea "charm.land/bubbletea/v2"
)

type panel int

const (
	todos panel = iota
	calendar
	memo
	start
	end
)

type listState struct {
	cursor   int
	selected map[int]bool
}

type addForm struct {
	step    int
	field   int
	fields  [2]textinput.Model
	note    textarea.Model
	item    todo
	drafts  [3][2]string
	visited [3]bool
}

type model struct {
	config           configuration
	configPath       string
	settings         *inputSettings
	items            []todo
	path             string
	focus            panel
	date             time.Time
	lists            [5]listState
	reveal           int
	width, height    int
	form             *addForm
	editor           *textarea.Model
	memoID           int
	memoRow, memoCol int
	help             []binding
	helpRow          int
	message          string
	deleting         []int
}

type refresh time.Time

func tick() tea.Cmd {
	return tea.Tick(time.Second, func(t time.Time) tea.Msg { return refresh(t) })
}

func (m *model) Init() tea.Cmd { return tick() }

func (m *model) visible(p panel) []todo {
	date := m.date.Format(dateLayout)
	now := time.Now()
	var items []todo
	for _, item := range m.items {
		switch p {
		case start:
			if item.Start.Date != date {
				continue
			}
		case end:
			if item.End.Date != date {
				continue
			}
		default:
			if item.ID != m.reveal && item.hidden(now) {
				continue
			}
		}
		items = append(items, item)
	}
	if p == todos {
		slices.SortStableFunc(items, func(a, b todo) int {
			switch {
			case a.End.Date == "" && b.End.Date != "":
				return 1
			case b.End.Date == "" && a.End.Date != "":
				return -1
			}
			if order := strings.Compare(a.End.Date, b.End.Date); order != 0 {
				return order
			}
			switch {
			case a.End.Clock == "" && b.End.Clock != "":
				return 1
			case b.End.Clock == "" && a.End.Clock != "":
				return -1
			}
			return strings.Compare(a.End.Clock, b.End.Clock)
		})
	}
	return items
}

func (m *model) current(p panel) (todo, bool) {
	items := m.visible(p)
	if len(items) == 0 {
		return todo{}, false
	}
	return items[min(m.lists[p].cursor, len(items)-1)], true
}

func (m *model) change(items []todo) bool {
	if err := writeJSON(m.path, items); err != nil {
		m.message = "Could not save todos: " + err.Error()
		return false
	}
	m.items = items
	return true
}

func (m *model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width, m.height = msg.Width, msg.Height
	case refresh:
		return m, tick()
	case tea.KeyPressMsg:
		wasEditing := m.editing()
		previousSettings := m.settings
		cmd := m.key(msg)
		if editing := m.editing(); editing != wasEditing && previousSettings == m.settings {
			m.runInputCommand(editing)
		}
		return m, cmd
	default:
		return m, m.updateInput(msg)
	}
	return m, nil
}

func (m *model) key(msg tea.KeyPressMsg) tea.Cmd {
	key := msg.String()
	if !m.insertMode() {
		switch key {
		case "q", "ctrl+c":
			return tea.Quit
		case "?":
			if m.help != nil {
				m.help = nil
			} else {
				m.openHelp()
			}
			return nil
		case ",":
			if m.settings == nil {
				m.settings = newInputSettings(m.config)
				m.settings.previousMessage = m.message
				m.settings.previousHelp = m.help
				m.settings.previousHelpRow = m.helpRow
				m.message, m.help = "", nil
				return nil
			}
		}
	}
	switch {
	case m.help != nil:
		switch key {
		case "esc":
			m.help = nil
		case "j":
			m.helpRow = min(m.helpRow+1, max(0, len(m.helpRows())-m.helpPage()))
		case "k":
			m.helpRow = max(0, m.helpRow-1)
		}
		return nil
	case m.message != "":
		m.message = ""
		return nil
	case m.settings != nil:
		return m.settingsKey(msg)
	case m.deleting != nil:
		switch key {
		case "y", "Y", "enter":
			items := slices.DeleteFunc(slices.Clone(m.items), func(t todo) bool {
				return slices.Contains(m.deleting, t.ID)
			})
			if m.change(items) {
				for i := range m.lists {
					for _, id := range m.deleting {
						delete(m.lists[i].selected, id)
					}
				}
			}
			m.deleting = nil
		case "n", "N", "esc":
			m.deleting = nil
		}
		return nil
	case m.form != nil:
		return m.formKey(msg)
	case m.editor != nil:
		if key == "esc" {
			items := slices.Clone(m.items)
			for i := range items {
				if items[i].ID == m.memoID {
					items[i].Memo = m.editor.Value()
					break
				}
			}
			if m.change(items) {
				m.editor = nil
			}
			return nil
		}
		return m.updateInput(msg)
	}

	switch key {
	case "1":
		m.focus = todos
	case "2":
		m.focus = calendar
	case "3":
		if m.calendarScreen() {
			m.focus = start
		} else {
			m.focus = memo
		}
	case "4":
		if m.calendarScreen() {
			m.focus = end
		}
	default:
		switch m.focus {
		case calendar:
			m.calendarKey(key)
		case memo:
			return m.memoKey(key)
		default:
			return m.listKey(key)
		}
	}
	return nil
}

func (m *model) calendarScreen() bool {
	return m.focus == calendar || m.focus == start || m.focus == end
}

func (m *model) calendarKey(key string) {
	switch key {
	case "h":
		m.date = m.date.AddDate(0, 0, -1)
	case "l":
		m.date = m.date.AddDate(0, 0, 1)
	case "j":
		m.date = m.date.AddDate(0, 0, 7)
	case "k":
		m.date = m.date.AddDate(0, 0, -7)
	case "t":
		m.date = time.Now()
	case "m":
		m.date = moveMonth(m.date, 1)
	case "M":
		m.date = moveMonth(m.date, -1)
	default:
		return
	}
	m.lists[start], m.lists[end] = listState{}, listState{}
}

func (m *model) listKey(key string) tea.Cmd {
	p := m.focus
	state := &m.lists[p]
	item, ok := m.current(p)
	switch key {
	case "j", "k":
		if !ok {
			return nil
		}
		items := m.visible(p)
		delta := 1
		if key == "k" {
			delta = -1
		}
		next := max(0, min(min(state.cursor, len(items)-1)+delta, len(items)-1))
		m.setCursor(p, items[next].ID)
	case "space":
		if !ok {
			return nil
		}
		if state.selected[item.ID] {
			delete(state.selected, item.ID)
			return nil
		}
		if state.selected == nil {
			state.selected = make(map[int]bool)
		}
		state.selected[item.ID] = true
		return m.listKey("j")
	case "esc":
		state.selected = nil
	case "enter":
		if ok && p != todos {
			m.reveal = 0
			if item.hidden(time.Now()) {
				m.reveal = item.ID
			}
			m.focus = todos
			m.setCursor(todos, item.ID)
		}
	case "a":
		if p == todos {
			m.form = &addForm{note: textarea.New()}
			return m.form.prepare(0, false)
		}
	case "e":
		if ok {
			m.form = &addForm{note: textarea.New(), item: item}
			return m.form.prepare(0, false)
		}
	case "d", "x":
		var targets []int
		for _, visible := range m.visible(p) {
			if state.selected[visible.ID] {
				targets = append(targets, visible.ID)
			}
		}
		if len(targets) == 0 && ok {
			targets = append(targets, item.ID)
		}
		if len(targets) == 0 {
			return nil
		}
		if key == "d" {
			m.deleting = targets
			return nil
		}
		items := slices.Clone(m.items)
		for i := range items {
			if slices.Contains(targets, items[i].ID) {
				items[i].Done = !items[i].Done
			}
		}
		m.change(items)
	}
	return nil
}

func (m *model) setCursor(p panel, id int) {
	if p == todos {
		if id != m.reveal {
			m.reveal = 0
		}
		m.memoRow, m.memoCol = 0, 0
	}
	for i, item := range m.visible(p) {
		if item.ID == id {
			m.lists[p].cursor = i
			return
		}
	}
}

func (m *model) memoKey(key string) tea.Cmd {
	item, ok := m.current(todos)
	if !ok {
		return nil
	}
	lines := strings.Split(item.Memo, "\n")
	m.memoRow = min(m.memoRow, len(lines)-1)
	col := m.memoCol
	switch key {
	case "h":
		col--
	case "l":
		col++
	case "j":
		m.memoRow = min(m.memoRow+1, len(lines)-1)
	case "k":
		m.memoRow = max(m.memoRow-1, 0)
	case "i":
		editor := textarea.New()
		editor.Prompt = ""
		editor.ShowLineNumbers = false
		editor.CharLimit, editor.MaxHeight = 0, 0
		editor.SetValue(item.Memo)
		editor.MoveToBegin()
		for i := 0; i < m.memoRow; i++ {
			editor.CursorDown()
		}
		editor.SetCursorColumn(m.memoCol)
		m.editor, m.memoID = &editor, item.ID
		return editor.Focus()
	}
	m.memoCol = max(0, min(col, len([]rune(lines[m.memoRow]))))
	return nil
}
