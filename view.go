package main

import (
	"fmt"
	"strings"
	"time"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"
)

var (
	active   = lipgloss.NewStyle().Foreground(lipgloss.Color("42"))
	dim      = lipgloss.NewStyle().Foreground(lipgloss.Color("245"))
	cursor   = lipgloss.NewStyle().Foreground(lipgloss.Color("231")).Background(lipgloss.Color("25"))
	selected = lipgloss.NewStyle().Foreground(lipgloss.Color("220"))
	danger   = lipgloss.NewStyle().Foreground(lipgloss.Color("203"))
)

type binding struct{ key, action string }

func (m *model) bindings() []binding {
	keys := m.localBindings()
	if m.settings == nil {
		keys = append(keys, binding{",", "input settings"})
	}
	return append(keys, binding{"q", "quit"})
}

func (m *model) localBindings() []binding {
	switch {
	case m.help != nil:
		return []binding{{"j/k", "scroll"}, {"esc", "close"}}
	case m.message != "":
		return []binding{{"esc", "dismiss error"}}
	case m.settings != nil:
		return []binding{{"tab", "change field"}, {"i", "edit"}, {"Enter/esc", "save and close"}, {"esc (Insert)", "save and leave insert"}}
	case m.deleting != nil:
		return []binding{{"y/Enter", "delete"}, {"n/esc", "cancel"}}
	case m.form != nil:
		next := "continue"
		if m.form.step == 2 {
			next = "save"
			if m.form.item.ID != 0 {
				next = "save changes"
			}
		}
		keys := []binding{{"tab", "change field"}, {"i", "edit"}, {"Shift+Enter", next}, {"esc", "cancel"}, {"esc (Insert)", "return to Normal"}}
		if m.form.step > 0 {
			keys = append(keys, binding{"Backspace", "previous step"})
		}
		if m.form.step == 0 {
			keys = append(keys, binding{"Enter (Insert)", "insert a newline in Memo"})
		}
		return keys
	}
	var keys []binding
	switch m.focus {
	case calendar:
		keys = []binding{{"h/j/k/l", "move date"}, {"t", "today"}, {"m/M", "next / previous month"}}
	case memo:
		keys = []binding{{"h/j/k/l", "move"}, {"i", "edit"}, {"esc (Insert)", "save memo"}, {"Enter (Insert)", "insert a newline"}, {"Backspace (Insert)", "delete previous character"}}
	default:
		keys = []binding{{"j/k", "move"}, {"Space", "select"}, {"e", "edit todo"}, {"esc", "clear selection"}, {"x", "toggle done"}, {"d", "delete"}}
		if m.focus == todos {
			keys = append(keys, binding{"a", "add todo"})
		} else {
			keys = append(keys, binding{"Enter", "jump to Todo"})
		}
	}
	return keys
}

func (m *model) openHelp() {
	m.help = append(m.bindings(), binding{"?", "show all keybindings"})
	m.helpRow = 0
}

func (m *model) helpPage() int { return max(1, m.height-5) }

func (m *model) footer() string {
	contentWidth := max(0, m.width-2)
	if m.insertMode() {
		label := ansi.Truncate("-- INSERT --", contentWidth, "")
		return " " + active.Render(label) + strings.Repeat(" ", contentWidth-lipgloss.Width(label)) + " "
	}
	right := "?: help"
	width := lipgloss.Width(right)
	if width >= contentWidth {
		return " " + ansi.Truncate(right, contentWidth, "") + " "
	}
	var parts []string
	for _, key := range m.bindings() {
		if strings.HasSuffix(key.key, " (Insert)") {
			continue
		}
		part := key.key + ": " + key.action
		next := strings.Join(append(parts, part), "  |  ")
		if lipgloss.Width(next) > contentWidth-width-1 {
			break
		}
		parts = append(parts, part)
	}
	left := strings.Join(parts, "  |  ")
	return " " + left + strings.Repeat(" ", contentWidth-width-lipgloss.Width(left)) + active.Render(right) + " "
}

func (m *model) View() tea.View {
	if m.width < 24 || m.height < 8 {
		view := tea.NewView(ansi.Truncate("Terminal too small", m.width, ""))
		view.AltScreen = true
		return view
	}
	calendarWidth := min(32, max(min(26, m.width/2), (m.width+8)/3))
	todoWidth := m.width - calendarWidth
	topHeight := max(3, (m.height-1)*6/10)
	bottomHeight := m.height - 1 - topHeight
	top := lipgloss.JoinHorizontal(lipgloss.Top,
		box("[1] Todo", m.listRows(todos, todoWidth-2, topHeight-2), todoWidth, topHeight, m.focus == todos),
		box("[2] Calendar", m.centeredCalendarRows(calendarWidth-2, topHeight-2), calendarWidth, topHeight, m.focus == calendar))
	var bottom string
	if m.calendarScreen() {
		left := m.width / 2
		bottom = lipgloss.JoinHorizontal(lipgloss.Top,
			box("[3] Start", m.listRows(start, left-2, bottomHeight-2), left, bottomHeight, m.focus == start),
			box("[4] End", m.listRows(end, m.width-left-2, bottomHeight-2), m.width-left, bottomHeight, m.focus == end))
	} else {
		bottom = box("[3] Memo", m.memoRows(m.width-2, bottomHeight-2), m.width, bottomHeight, m.focus == memo)
	}
	background := top + "\n" + bottom + "\n" + m.footer()
	if overlay := m.modal(); overlay != "" {
		width, height := lipgloss.Size(overlay)
		if height >= m.height {
			overlay = strings.Join(strings.Split(overlay, "\n")[:m.height-1], "\n")
			height = m.height - 1
		}
		background = lipgloss.NewCompositor(lipgloss.NewLayer(background),
			lipgloss.NewLayer(overlay).X((m.width-width)/2).Y(max(0, (m.height-1-height)/2))).Render()
	}
	view := tea.NewView(background)
	view.AltScreen = true
	return view
}

func box(title string, rows []string, width, height int, focused bool) string {
	return boxWithFooter(title, rows, width, height, focused, "")
}

func boxWithFooter(title string, rows []string, width, height int, focused bool, footer string) string {
	if height < 2 {
		return strings.Repeat(" ", width)
	}
	border := dim
	if focused {
		border = active
	}
	title = ansi.Truncate(" "+title+" ", width-2, "")
	var out []string
	out = append(out, border.Render("╭"+title+strings.Repeat("─", width-2-lipgloss.Width(title))+"╮"))
	for i := 0; i < height-2; i++ {
		var row string
		if i < len(rows) {
			row = ansi.Truncate(rows[i], width-2, "…")
		}
		out = append(out, border.Render("│")+row+strings.Repeat(" ", width-2-lipgloss.Width(row))+border.Render("│"))
	}
	bottom := border.Render("╰" + strings.Repeat("─", width-2) + "╯")
	if footer != "" {
		label := ansi.Truncate(" "+footer+" ", width-3, "")
		bottom = border.Render("╰"+strings.Repeat("─", width-3-lipgloss.Width(label))) + label + border.Render("─╯")
	}
	return strings.Join(append(out, bottom), "\n")
}

func (m *model) listRows(p panel, width, height int) []string {
	items := m.visible(p)
	if len(items) == 0 {
		return nil
	}
	state := m.lists[p]
	current := min(state.cursor, len(items)-1)
	now := time.Now()
	today := now.Format(dateLayout)
	var rows []string
	var currentRow, currentEnd int
	for i := max(0, current-height+1); i < len(items) && (i <= current || len(rows) < currentRow+height); i++ {
		if i == current {
			currentRow = len(rows)
		}
		item := items[i]
		focused := i == current && m.focus == p
		style := lipgloss.NewStyle()
		if focused {
			style = cursor
		}
		if item.Done {
			style = style.Foreground(active.GetForeground())
		} else if p == todos {
			remaining := item.End.remaining(now)
			switch {
			case remaining < 0:
				style = style.Foreground(danger.GetForeground())
			case item.End.Clock == "" && item.End.Date == today,
				item.End.Clock != "" && remaining <= 24*time.Hour:
				style = style.Foreground(selected.GetForeground())
			}
		}
		mark := " "
		if state.selected[item.ID] {
			mark = selected.Render("▌")
		}
		status := "[ ]"
		if item.Done {
			status = "[✓]"
		}
		title := status + " " + clean(item.Title)
		var timing string
		switch p {
		case start:
			if clock := item.Start.timeLabel(); clock != "" {
				timing = clock + " ~"
			}
		case end:
			if clock := item.End.timeLabel(); clock != "" {
				timing = "~ " + clock
			}
		default:
			if a, b := item.Start.label(), item.End.label(); a != "" || b != "" {
				timing = strings.TrimSpace(a + " ~ " + b)
			}
		}
		textWidth := max(0, width-1)
		if timing != "" && lipgloss.Width(title)+lipgloss.Width(timing)+1 > textWidth && height > 1 {
			line := ansi.Truncate(title, textWidth, "…")
			detail := ansi.Truncate(timing, textWidth, "…")
			if focused {
				line += strings.Repeat(" ", textWidth-lipgloss.Width(line))
			}
			detail = strings.Repeat(" ", textWidth-lipgloss.Width(detail)) + detail
			rows = append(rows, mark+style.Render(line), " "+style.Render(detail))
			if i == current {
				currentEnd = len(rows)
			}
			continue
		}
		line := ansi.Truncate(title, max(0, textWidth-lipgloss.Width(timing)-1), "…")
		if timing == "" {
			line = ansi.Truncate(title, textWidth, "…")
		}
		line += strings.Repeat(" ", max(0, textWidth-lipgloss.Width(line)-lipgloss.Width(timing))) + timing
		rows = append(rows, mark+style.Render(line))
		if i == current {
			currentEnd = len(rows)
		}
	}
	from := max(0, currentEnd-height)
	return rows[from:min(len(rows), from+height)]
}

func (m *model) calendarRows() []string {
	date := m.date
	chosen := date.Format(dateLayout)
	today := time.Now().In(date.Location()).Format(dateLayout)
	completed := make(map[string]bool)
	for _, item := range m.items {
		if due := item.End.Date; due != "" {
			done, exists := completed[due]
			completed[due] = item.Done && (!exists || done)
		}
	}
	todayStyle := lipgloss.NewStyle().Foreground(lipgloss.Color("39"))
	first := time.Date(date.Year(), date.Month(), 1, 0, 0, 0, 0, date.Location())
	day := first.AddDate(0, 0, -(int(first.Weekday())+6)%7)
	rows := []string{date.Format("January 2006"), "", "Mo Tu We Th Fr Sa Su"}
	for day.Before(first.AddDate(0, 1, 0)) {
		var cells []string
		for range 7 {
			cell := fmt.Sprintf("%2d", day.Day())
			dateKey := day.Format(dateLayout)
			done, hasTodos := completed[dateKey]
			switch {
			case dateKey == chosen:
				cell = cursor.Render(cell)
			case dateKey == today:
				cell = todayStyle.Render(cell)
			case hasTodos && done:
				cell = active.Render(cell)
			case hasTodos && dateKey < today:
				cell = danger.Render(cell)
			case hasTodos:
				cell = selected.Render(cell)
			case day.Month() != date.Month():
				cell = dim.Render(cell)
			}
			cells = append(cells, cell)
			day = day.AddDate(0, 0, 1)
		}
		rows = append(rows, strings.Join(cells, " "))
	}
	return rows
}

func (m *model) centeredCalendarRows(width, height int) []string {
	rows := m.calendarRows()
	centered := make([]string, max(0, (height-len(rows))/2))
	for _, row := range rows {
		centered = append(centered, lipgloss.PlaceHorizontal(width, lipgloss.Center, ansi.Truncate(row, width, "")))
	}
	return centered
}

func clean(s string) string {
	return strings.Map(func(r rune) rune {
		if r < 32 && r != '\n' || r >= 127 && r < 160 {
			return ' '
		}
		return r
	}, s)
}

func (m *model) memoRows(width, height int) []string {
	textWidth := max(1, width-2)
	if m.editor != nil {
		m.editor.SetWidth(textWidth)
		m.editor.SetHeight(max(1, height))
		return paddedInputRows(m.editor.View())
	}
	item, ok := m.current(todos)
	if !ok {
		return nil
	}
	var rows []string
	caret := 0
	for i, line := range strings.Split(clean(item.Memo), "\n") {
		if m.focus == memo && i == m.memoRow {
			caret = len(rows)
			runes := []rune(line + " ")
			col := min(m.memoCol, len(runes)-1)
			line = string(runes[:col]) + cursor.Render(string(runes[col])) + string(runes[col+1:])
		}
		rows = append(rows, paddedInputRows(ansi.Hardwrap(line, textWidth, true))...)
	}
	return rows[max(0, caret-height+1):]
}

func paddedInputRows(view string) []string {
	rows := strings.Split(view, "\n")
	for i := range rows {
		rows[i] = " " + rows[i] + " "
	}
	return rows
}

func (m *model) modal() string {
	width := min(m.width-2, 68)
	var title string
	var rows []string
	switch {
	case m.help != nil:
		title = "Keybindings"
		help := m.helpRows()
		from := min(m.helpRow, max(0, len(help)-m.helpPage()))
		rows = help[from:min(len(help), from+m.helpPage())]
	case m.message != "":
		title = "Error"
		rows = strings.Split(ansi.Hardwrap(clean(m.message), width-2, true), "\n")
	case m.settings != nil:
		settings := m.settings
		labels := []string{"Insert command", "Normal command"}
		var fields []string
		for i := range settings.fields {
			settings.fields[i].SetWidth(width - 5)
			fields = append(fields, box(labels[i], paddedInputRows(settings.fields[i].View()), width, 3, settings.field == i))
		}
		return strings.Join(fields, "\n")
	case m.deleting != nil:
		message := fmt.Sprintf("Delete %d todo(s)?", len(m.deleting))
		options := active.Render("y") + "es  " + danger.Render("n") + "o"
		return boxWithFooter("Delete", []string{message}, width, 3, true, options)
	case m.form != nil:
		return m.addModal(width)
	default:
		return ""
	}
	return box(title, rows, width, min(len(rows)+2, m.height-1), true)
}

func (m *model) addModal(width int) string {
	f := m.form
	steps := []string{"Title, Memo", "Start Time", "End Time"}
	if width < 38 {
		steps = []string{"Title", "Start", "End"}
	}
	steps[f.step] = active.Render(steps[f.step])
	progress := lipgloss.PlaceHorizontal(width-2, lipgloss.Right, strings.Join(steps, " → "))
	input := func(label string, field int) string {
		f.fields[field].SetWidth(width - 5)
		return box(label, paddedInputRows(f.fields[field].View()), width, 3, f.field == field)
	}
	if f.step == 0 {
		f.note.SetWidth(width - 4)
		f.note.SetHeight(max(1, min(4, m.height-7)))
		lines := paddedInputRows(f.note.View())
		return input("Title", 0) + "\n" + box("Memo", lines, width, len(lines)+2, f.field == 1) + "\n " + progress + " "
	}

	prefix := "End"
	if f.step == 1 {
		prefix = "Start"
	}
	fields := input(prefix+" date", 0) + "\n" + input(prefix+" time", 1)
	formats := []string{"Date: YYYYMMDD or YYMMDD", "Time: HHMM (24-hour)"}
	if width-2 < lipgloss.Width(formats[0]) {
		formats[0] = "Date YYYYMMDD/YYMMDD"
	}
	return fields + "\n" + box("Help", formats, width, len(formats)+2, false) + "\n " + progress + " "
}

func (m *model) helpRows() []string {
	width := max(1, min(m.width-4, 66))
	keyWidth := min(20, max(1, width/2))
	var rows []string
	for _, item := range m.help {
		columnWidth := max(1, width-keyWidth-2)
		keyLines := strings.Split(ansi.Hardwrap(item.key, keyWidth, true), "\n")
		actionLines := strings.Split(ansi.Wrap(item.action, columnWidth, ""), "\n")
		for i := range max(len(keyLines), len(actionLines)) {
			var key, action string
			if i < len(keyLines) {
				key = keyLines[i]
			}
			if i < len(actionLines) {
				action = actionLines[i]
			}
			rows = append(rows, strings.Repeat(" ", keyWidth-lipgloss.Width(key))+active.Render(key)+"  "+action)
		}
	}
	return rows
}
