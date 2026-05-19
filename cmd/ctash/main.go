package main

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"os/signal"
	"strings"
	"time"

	"ctash"
	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

type pickerAction int

const (
	pickApply pickerAction = iota
	pickDrop
)

func main() {
	if err := run(os.Args[1:], os.Stdin, os.Stdout, os.Stderr); err != nil {
		var exitErr *exec.ExitError
		if errors.As(err, &exitErr) {
			os.Exit(exitErr.ExitCode())
		}
		if errors.Is(err, context.Canceled) {
			os.Exit(130)
		}
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func run(args []string, stdin io.Reader, stdout, stderr io.Writer) error {
	if len(args) > 0 {
		switch args[0] {
		case "-h", "--help", "help":
			printUsage(stdout)
			return nil
		case "-v", "--version", "version":
			fmt.Fprintf(stdout, "ctash %s\n", ctash.Version)
			return nil
		}
	}

	vaultPath, err := ctash.VaultFilePath()
	if err != nil {
		return err
	}
	if len(args) == 0 {
		return pickEntry(vaultPath, pickApply, stdout)
	}

	switch args[0] {
	case "create":
		return createEntry(vaultPath, args[1:], stdin, stdout)
	case "list":
		return pickEntry(vaultPath, pickApply, stdout)
	case "apply":
		if len(args) == 1 {
			return pickEntry(vaultPath, pickApply, stdout)
		}
		return executeEntry(vaultPath, args[1], stdout)
	case "drop":
		if len(args) == 1 {
			return pickEntry(vaultPath, pickDrop, stdout)
		}
		return dropEntry(vaultPath, args[1], stdout)
	default:
		return fmt.Errorf("unknown command: %s", args[0])
	}
}

func printUsage(stdout io.Writer) {
	fmt.Fprint(stdout, `ctash stores and runs local single-line command stashes.

Usage:
  ctash                         Open the interactive command picker
  ctash create                  Create a command stash interactively
  ctash create "command"         Create an auto-indexed stash
  ctash create "key" "command"   Create a named stash
  ctash list                    Open the interactive command picker
  ctash apply                   Open the interactive command picker
  ctash apply "key"              Run a named stash
  ctash drop                    Open the interactive delete picker
  ctash drop "key"               Delete a named stash
  ctash version                 Print the ctash version

Picker keys: / search, up/down items, enter apply, x delete from items, y/n confirm delete, esc/left back or exit, right does nothing.
Set CTASH_CONFIG_DIR to override the base config directory.
`)
}

func confirmationLine(message string) string {
	return titleStyle.Render("●") + " " + commandStyle.Render(message)
}

func createEntry(vaultPath string, args []string, stdin io.Reader, stdout io.Writer) error {
	var name, command string
	switch len(args) {
	case 0:
		reader := bufio.NewReader(stdin)
		var err error
		name, err = prompt(reader, stdout, "Key name (blank for next index): ")
		if err != nil {
			return err
		}
		command, err = prompt(reader, stdout, "Command: ")
		if err != nil {
			return err
		}
		if hasExtraInput(stdin, reader) {
			return errors.New("cmd must be a single line")
		}
	case 1:
		command = args[0]
	default:
		name = args[0]
		command = strings.Join(args[1:], " ")
	}

	vault, err := ctash.LoadVault(vaultPath)
	if err != nil {
		return err
	}
	savedName, updated, err := ctash.CreateEntry(vault, name, ctash.VaultEntry{Cmd: command})
	if err != nil {
		return err
	}
	if err := ctash.SaveVault(vaultPath, updated); err != nil {
		return err
	}
	fmt.Fprintln(stdout, confirmationLine(fmt.Sprintf("Added ctash entry: %s", savedName)))
	fmt.Fprintf(stdout, "Run it with: ctash apply %s\n", savedName)
	return nil
}

func hasExtraInput(stdin io.Reader, reader *bufio.Reader) bool {
	file, ok := stdin.(*os.File)
	if ok && isCharDevice(file) {
		return false
	}
	rest, err := io.ReadAll(reader)
	return err == nil && strings.TrimSpace(string(rest)) != ""
}

func isCharDevice(file *os.File) bool {
	info, err := file.Stat()
	return err == nil && info.Mode()&os.ModeCharDevice != 0
}

func prompt(reader *bufio.Reader, stdout io.Writer, message string) (string, error) {
	fmt.Fprint(stdout, message)
	value, err := reader.ReadString('\n')
	if err != nil && !errors.Is(err, io.EOF) {
		return "", err
	}
	value = strings.TrimRight(value, "\r\n")
	if errors.Is(err, io.EOF) && value == "" {
		return "", io.ErrUnexpectedEOF
	}
	return value, nil
}

func pickEntry(vaultPath string, action pickerAction, stdout io.Writer) error {
	vault, err := ctash.LoadVault(vaultPath)
	if err != nil {
		return err
	}
	entries := ctash.ListEntriesForDir(vault, currentDir())
	if len(entries) == 0 {
		fmt.Fprintln(stdout, "No ctash entries found. Run `ctash create` to add one.")
		return nil
	}
	if !hasTTY() {
		printTable(stdout, entries)
		return nil
	}

	model := newPickerModel(vaultPath, action, entries)
	program := tea.NewProgram(model, tea.WithAltScreen(), tea.WithInputTTY(), tea.WithOutput(stdout))
	finalModel, err := program.Run()
	if err != nil {
		printTable(stdout, entries)
		return nil
	}
	picker, ok := finalModel.(pickerModel)
	if !ok {
		return nil
	}
	if picker.err != nil {
		return picker.err
	}
	if picker.executeName != "" {
		return executeEntry(vaultPath, picker.executeName, stdout)
	}
	return nil
}

func printTable(stdout io.Writer, entries []ctash.EntrySummary) {
	fmt.Fprintln(stdout, "NAME\tUSES\tCOMMAND")
	for _, entry := range entries {
		fmt.Fprintf(stdout, "%s\t%d\t%s\n", entry.Name, entry.UseCount, entry.Cmd)
	}
}

type focusArea int

const (
	focusList focusArea = iota
	focusSearch
)

type pickerModel struct {
	vaultPath     string
	action        pickerAction
	entries       []ctash.EntrySummary
	search        textinput.Model
	focus         focusArea
	selected      int
	scroll        int
	width         int
	height        int
	confirming    bool
	confirmChoice int
	notice        string
	executeName   string
	err           error
}

var (
	accentColor       = lipgloss.Color("#b53a43")
	secondaryAccent   = lipgloss.Color("230")
	actionColor       = lipgloss.Color("67")
	activeBorder      = lipgloss.Color("#b53a43")
	inactiveBorder    = lipgloss.Color("240")
	mutedColor        = lipgloss.Color("244")
	textColor         = lipgloss.Color("230")
	titleStyle        = lipgloss.NewStyle().Foreground(accentColor).Bold(true)
	secondaryStyle    = lipgloss.NewStyle().Foreground(actionColor).Bold(true)
	mutedStyle        = lipgloss.NewStyle().Foreground(mutedColor)
	noticeStyle       = lipgloss.NewStyle().Foreground(accentColor).Bold(true)
	confirmStyle      = lipgloss.NewStyle().Foreground(accentColor).Bold(true)
	accentButtonStyle = lipgloss.NewStyle().Foreground(textColor).Background(accentColor).Bold(true).Padding(0, 1)
	selectedStyle     = lipgloss.NewStyle().Foreground(accentColor).Bold(true)
	commandStyle      = lipgloss.NewStyle().Foreground(textColor)
	actionsTitle      = lipgloss.NewStyle().Foreground(textColor).Bold(true)
	pipeStyle         = lipgloss.NewStyle().Foreground(secondaryAccent).Bold(true)
	separatorStyle    = lipgloss.NewStyle().Foreground(inactiveBorder)
)

func newPickerModel(vaultPath string, action pickerAction, entries []ctash.EntrySummary) pickerModel {
	search := textinput.New()
	search.Prompt = ""
	search.Placeholder = "type to search commands"
	search.PromptStyle = commandStyle
	search.TextStyle = commandStyle
	search.PlaceholderStyle = mutedStyle
	search.Cursor.Style = titleStyle
	search.Blur()
	return pickerModel{vaultPath: vaultPath, action: action, entries: entries, search: search, focus: focusList}
}

func (m pickerModel) Init() tea.Cmd {
	return nil
}

func (m pickerModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
		m.resizeSearch()
		m.keepSelectionVisible()
		return m, nil
	case tea.KeyMsg:
		key := msg.String()
		if m.confirming {
			switch key {
			case "ctrl+c":
				return m, tea.Quit
			case "left", "right", "up", "down":
				if m.confirmChoice == 0 {
					m.confirmChoice = 1
				} else {
					m.confirmChoice = 0
				}
				return m, nil
			case "y", "Y":
				m.confirmChoice = 0
				return m.deleteSelected()
			case "n", "N", "esc":
				m.confirming = false
				m.confirmChoice = 1
				return m, nil
			case "enter":
				if m.confirmChoice == 0 {
					return m.deleteSelected()
				}
				m.confirming = false
				m.confirmChoice = 1
				return m, nil
			}
			return m, nil
		}
		if m.focus == focusSearch {
			switch key {
			case "esc", "left":
				m.search.SetValue("")
				m.focus = focusList
				m.search.Blur()
				m.selected = 0
				m.scroll = 0
				return m, nil
			case "up":
				return m, nil
			case "down":
				m.focus = focusList
				m.search.Blur()
				m.selected = 0
				m.scroll = 0
				return m, nil
			case "enter":
				m.focus = focusList
				m.search.Blur()
				m.selected = 0
				m.scroll = 0
				return m, nil
			case "x", "X":
				return m, nil
			}
			var cmd tea.Cmd
			m.search, cmd = m.search.Update(msg)
			m.selected = 0
			m.scroll = 0
			return m, cmd
		}

		switch key {
		case "ctrl+c", "esc", "left":
			return m, tea.Quit
		case "/":
			m.focus = focusSearch
			m.search.Focus()
			return m, nil
		case "right":
			return m, nil
		case "up", "down", "enter":
			return m.moveOrApply(key)
		case "x", "X":
			if len(m.visibleEntries()) > 0 {
				m.confirming = true
				m.confirmChoice = 1
			}
			return m, nil
		}
	}
	return m, nil
}

func (m pickerModel) moveOrApply(key string) (tea.Model, tea.Cmd) {
	visible := m.visibleEntries()
	if len(visible) == 0 {
		return m, nil
	}
	switch key {
	case "up":
		if m.selected == 0 {
			m.focus = focusSearch
			m.search.Focus()
			return m, nil
		}
		m.selected--
	case "down":
		if m.selected < len(visible)-1 {
			m.selected++
		}
	case "enter":
		if m.action == pickDrop {
			m.confirming = true
			m.confirmChoice = 1
			return m, nil
		}
		m.executeName = visible[m.selected].Name
		return m, tea.Quit
	}
	m.keepSelectionVisible()
	return m, nil
}

func (m pickerModel) View() string {
	if m.width == 0 {
		m.width = 80
	}
	if m.height == 0 {
		m.height = 24
	}
	contentWidth := max(24, m.width-4)
	header := m.headerView(contentWidth)
	itemsBox := labeledBox("Command list", m.itemsView(contentWidth), contentWidth, m.listHeight(), m.focus == focusList)
	parts := []string{header, itemsBox}
	if m.notice != "" {
		parts = append(parts, noticeStyle.Render(m.notice))
	}
	parts = append(parts, m.actionHints())
	view := lipgloss.NewStyle().Padding(1, 1).Render(strings.Join(parts, "\n"))
	if m.confirming {
		return overlayCenter(view, m.confirmDialog())
	}
	return view
}

func (m pickerModel) confirmDialog() string {
	entry := m.currentEntry()
	name := "this command"
	if entry != nil {
		name = entry.Name
	}
	yes := commandStyle.Render("[Yes]")
	no := commandStyle.Render("[No]")
	if m.confirmChoice == 0 {
		yes = accentButtonStyle.Render("[Yes]")
	} else {
		no = accentButtonStyle.Render("[No]")
	}
	body := strings.Join([]string{
		commandStyle.Render(fmt.Sprintf("Delete %q from ctash?", name)),
		"",
		lipgloss.JoinHorizontal(lipgloss.Center, yes, "  ", no),
		"",
		mutedStyle.Render("←/→ choose  enter confirm  esc cancel"),
	}, "\n")
	return labeledBox("Confirm delete", body, clamp(m.width-8, 34, 62), 11, true)
}

func overlayCenter(base string, modal string) string {
	baseLines := strings.Split(base, "\n")
	modalLines := strings.Split(modal, "\n")
	baseWidth := lipgloss.Width(base)
	baseHeight := len(baseLines)
	modalWidth := lipgloss.Width(modal)
	modalHeight := len(modalLines)
	startRow := max(0, (baseHeight-modalHeight)/2)
	startCol := max(0, (baseWidth-modalWidth)/2)
	for i, modalLine := range modalLines {
		row := startRow + i
		baseLines[row] = overlayLine(baseLines[row], modalLine, startCol)
	}
	return strings.Join(baseLines, "\n")
}

func overlayLine(base string, modal string, startCol int) string {
	baseWidth := lipgloss.Width(base)
	modalWidth := lipgloss.Width(modal)
	if baseWidth < startCol+modalWidth {
		base += strings.Repeat(" ", startCol+modalWidth-baseWidth)
	}
	runes := []rune(base)
	left := runesByWidth(runes, 0, startCol)
	right := runesByWidth(runes, startCol+modalWidth, lipgloss.Width(base))
	return string(left) + modal + string(right)
}

func runesByWidth(runes []rune, startWidth int, endWidth int) []rune {
	var out []rune
	width := 0
	for _, r := range runes {
		next := width + lipgloss.Width(string(r))
		if next > startWidth && width < endWidth {
			out = append(out, r)
		}
		width = next
		if width >= endWidth {
			break
		}
	}
	return out
}

func (m pickerModel) headerView(width int) string {
	pwdWidth := clamp(width/3, 18, 38)
	if width < 62 {
		pwdWidth = width
		m.search.Width = max(12, width-4)
		return strings.Join([]string{
			labeledBoxWithColor("PWD", m.pwdView(pwdWidth), pwdWidth, 3, secondaryAccent),
			labeledBox("Search", m.search.View(), width, 3, m.focus == focusSearch),
		}, "\n")
	}
	searchWidth := max(20, width-pwdWidth-2)
	m.search.Width = max(12, searchWidth-4)
	pwdBox := labeledBoxWithColor("PWD", m.pwdView(pwdWidth), pwdWidth, 3, secondaryAccent)
	searchBox := labeledBox("Search", m.search.View(), searchWidth, 3, m.focus == focusSearch)
	return lipgloss.JoinHorizontal(lipgloss.Top, pwdBox, "  ", searchBox)
}

func (m pickerModel) pwdView(width int) string {
	pwd, err := os.Getwd()
	if err != nil {
		pwd = "unknown"
	}
	available := max(4, width-4)
	return leftEllipsize(pwd, available)
}

func labeledBox(label, content string, width, height int, active bool) string {
	border := inactiveBorder
	if active {
		border = activeBorder
	}
	return labeledBoxWithColor(label, content, width, height, border)
}

func labeledBoxWithColor(label, content string, width, height int, border lipgloss.Color) string {
	if width < 8 {
		width = 8
	}
	if height < 3 {
		height = 3
	}
	label = " " + label + " "
	labelWidth := lipgloss.Width(label)
	innerWidth := max(1, width-4)
	topFill := max(0, width-2-labelWidth)
	borderStyle := lipgloss.NewStyle().Foreground(border)
	labelStyle := lipgloss.NewStyle().Foreground(border).Bold(true)
	top := borderStyle.Render("╭") + labelStyle.Render(label) + borderStyle.Render(strings.Repeat("─", topFill)+"╮")
	bottom := borderStyle.Render("╰" + strings.Repeat("─", max(0, width-2)) + "╯")
	lines := strings.Split(content, "\n")
	bodyRows := max(1, height-2)
	body := make([]string, 0, bodyRows)
	for i := 0; i < bodyRows; i++ {
		line := ""
		if i < len(lines) {
			line = ellipsize(lines[i], innerWidth)
		}
		pad := max(0, innerWidth-lipgloss.Width(line))
		body = append(body, borderStyle.Render("│ ")+line+strings.Repeat(" ", pad)+borderStyle.Render(" │"))
	}
	return strings.Join(append(append([]string{top}, body...), bottom), "\n")
}

func boxStyle(active bool) lipgloss.Style {
	border := inactiveBorder
	if active {
		border = activeBorder
	}
	return lipgloss.NewStyle().Border(lipgloss.RoundedBorder()).BorderForeground(border).Padding(0, 1)
}

func (m pickerModel) itemsView(width int) string {
	visible := m.visibleEntries()
	if len(visible) == 0 {
		return mutedStyle.Render("No matches")
	}
	rows := m.visibleRows()
	start := m.scroll
	end := min(len(visible), start+max(0, rows-2))
	lineWidth := max(28, width-6)
	keyW, cmdW, usesW, lastW := columnWidths(lineWidth)
	lines := []string{
		tableLine("Key", "Command", "Uses", "Last used", keyW, cmdW, usesW, lastW, actionsTitle),
		separatorStyle.Render(strings.Repeat("─", lineWidth)),
	}
	for i := start; i < end; i++ {
		entry := visible[i]
		key := entry.Name
		if i == m.selected && m.focus == focusList {
			key = "> " + key
		} else {
			key = "  " + key
		}
		style := commandStyle
		if i == m.selected && m.focus == focusList {
			style = selectedStyle
		}
		lines = append(lines, tableLine(key, entry.Cmd, fmt.Sprintf("%d", entry.UseCount), relativeTime(entry.LastUsedAt), keyW, cmdW, usesW, lastW, style))
	}
	return strings.Join(lines, "\n")
}

func columnWidths(width int) (int, int, int, int) {
	available := max(16, width-9)
	keyW := max(4, available*25/100)
	cmdW := max(7, available*55/100)
	usesW := max(4, available*8/100)
	lastW := max(6, available-keyW-cmdW-usesW)
	return keyW, cmdW, usesW, lastW
}

func tableLine(key, command, uses, last string, keyW, cmdW, usesW, lastW int, style lipgloss.Style) string {
	cells := []string{
		padRight(ellipsize(key, keyW), keyW),
		padRight(ellipsize(command, cmdW), cmdW),
		padRight(ellipsize(uses, usesW), usesW),
		padRight(ellipsize(last, lastW), lastW),
	}
	sep := separatorStyle.Render(" │ ")
	return style.Render(cells[0]) + sep + style.Render(cells[1]) + sep + style.Render(cells[2]) + sep + style.Render(cells[3])
}

func padRight(value string, width int) string {
	pad := max(0, width-lipgloss.Width(value))
	return value + strings.Repeat(" ", pad)
}

func (m pickerModel) actionHints() string {
	items := []string{
		actionHint("/", "search"),
		actionHint("↑/↓", "navigate"),
		actionHint("enter", "apply"),
		actionHint("x", "delete"),
		actionHint("esc", "back/exit"),
	}
	if m.action == pickDrop {
		items[2] = actionHint("enter", "delete")
	}
	if m.focus == focusSearch {
		items = []string{
			actionHint("type", "search"),
			actionHint("↑/↓", "items"),
			actionHint("esc", "clear"),
			actionHint("x", "disabled"),
		}
	}
	return actionsTitle.Render("Actions:") + " " + strings.Join(items, pipeStyle.Render(" | "))
}

func actionHint(key, label string) string {
	return secondaryStyle.Render(key) + actionsTitle.Render(" - "+label)
}

func currentDir() string {
	dir, err := os.Getwd()
	if err != nil {
		return ""
	}
	return dir
}

func (m pickerModel) visibleEntries() []ctash.EntrySummary {
	query := strings.ToLower(strings.TrimSpace(m.search.Value()))
	if query == "" {
		return m.entries
	}
	visible := make([]ctash.EntrySummary, 0, len(m.entries))
	for _, entry := range m.entries {
		if strings.Contains(strings.ToLower(entry.Name), query) || strings.Contains(strings.ToLower(entry.Cmd), query) {
			visible = append(visible, entry)
		}
	}
	return visible
}

func (m pickerModel) currentEntry() *ctash.EntrySummary {
	visible := m.visibleEntries()
	if len(visible) == 0 || m.selected < 0 || m.selected >= len(visible) {
		return nil
	}
	return &visible[m.selected]
}

func (m *pickerModel) keepSelectionVisible() {
	visible := m.visibleEntries()
	if len(visible) == 0 {
		m.selected = 0
		m.scroll = 0
		return
	}
	if m.selected >= len(visible) {
		m.selected = len(visible) - 1
	}
	if m.selected < 0 {
		m.selected = 0
	}
	rows := m.visibleRows()
	if m.selected < m.scroll {
		m.scroll = m.selected
	}
	if m.selected >= m.scroll+rows {
		m.scroll = m.selected - rows + 1
	}
	if m.scroll < 0 {
		m.scroll = 0
	}
}

func (m pickerModel) visibleRows() int {
	return max(1, m.listHeight()-2)
}

func (m pickerModel) listHeight() int {
	return max(5, m.height-9)
}

func (m *pickerModel) resizeSearch() {
	m.search.Width = max(12, m.width-10)
}

func (m pickerModel) deleteSelected() (tea.Model, tea.Cmd) {
	entry := m.currentEntry()
	if entry == nil {
		m.confirming = false
		return m, nil
	}
	vault, err := ctash.LoadVault(m.vaultPath)
	if err != nil {
		m.err = err
		return m, tea.Quit
	}
	updated, err := ctash.DeleteEntry(vault, entry.Name)
	if err != nil {
		m.err = err
		return m, tea.Quit
	}
	if err := ctash.SaveVault(m.vaultPath, updated); err != nil {
		m.err = err
		return m, tea.Quit
	}
	m.entries = ctash.ListEntriesForDir(updated, currentDir())
	m.confirming = false
	m.confirmChoice = 1
	m.notice = confirmationLine(fmt.Sprintf("Dropped ctash entry: %s", entry.Name))
	m.keepSelectionVisible()
	if len(m.entries) == 0 {
		return m, tea.Quit
	}
	return m, nil
}

func ellipsize(value string, width int) string {
	if width <= 0 {
		return ""
	}
	if lipgloss.Width(value) <= width {
		return value
	}
	if width <= 1 {
		return "…"
	}
	runes := []rune(value)
	for len(runes) > 0 && lipgloss.Width(string(runes))+1 > width {
		runes = runes[:len(runes)-1]
	}
	return string(runes) + "…"
}

func relativeTime(value string) string {
	if value == "" {
		return "never"
	}
	t, err := time.Parse(time.RFC3339Nano, value)
	if err != nil {
		return "older than 1 month"
	}
	d := time.Since(t)
	if d < time.Minute {
		return "just now"
	}
	if d < time.Hour {
		mins := int(d.Minutes())
		if mins == 1 {
			return "1 min ago"
		}
		return fmt.Sprintf("%d mins ago", mins)
	}
	if d < 24*time.Hour {
		hrs := int(d.Hours())
		if hrs == 1 {
			return "1 hr ago"
		}
		return fmt.Sprintf("%d hrs ago", hrs)
	}
	if d < 7*24*time.Hour {
		days := int(d.Hours() / 24)
		if days == 1 {
			return "1 day ago"
		}
		return fmt.Sprintf("%d days ago", days)
	}
	if d < 30*24*time.Hour {
		weeks := int(d.Hours() / (24 * 7))
		if weeks <= 1 {
			return "1 week ago"
		}
		return fmt.Sprintf("%d weeks ago", weeks)
	}
	return "older than 1 month"
}

func leftEllipsize(value string, width int) string {
	if width <= 0 {
		return ""
	}
	if lipgloss.Width(value) <= width {
		return value
	}
	if width <= 1 {
		return "…"
	}
	runes := []rune(value)
	for len(runes) > 0 && lipgloss.Width(string(runes))+1 > width {
		runes = runes[1:]
	}
	return "…" + string(runes)
}

func min(left, right int) int {
	if left < right {
		return left
	}
	return right
}

func hasTTY() bool {
	file, err := os.OpenFile("/dev/tty", os.O_RDWR, 0)
	if err != nil {
		return false
	}
	file.Close()
	return true
}

func displayTime(value string) string {
	if value == "" {
		return "never"
	}
	return value
}

func clamp(value, minValue, maxValue int) int {
	if value < minValue {
		return minValue
	}
	if value > maxValue {
		return maxValue
	}
	return value
}

func max(left, right int) int {
	if left > right {
		return left
	}
	return right
}

func dropEntry(vaultPath, target string, stdout io.Writer) error {
	vault, err := ctash.LoadVault(vaultPath)
	if err != nil {
		return err
	}
	updated, err := ctash.DeleteEntry(vault, target)
	if err != nil {
		return err
	}
	if err := ctash.SaveVault(vaultPath, updated); err != nil {
		return err
	}
	fmt.Fprintln(stdout, confirmationLine(fmt.Sprintf("Dropped ctash entry: %s", target)))
	return nil
}

func executeEntry(vaultPath, target string, stdout io.Writer) error {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()

	fmt.Fprintln(stdout, confirmationLine(fmt.Sprintf("Applied ctash entry: %s", target)))
	return ctash.RunEntry(ctx, vaultPath, target, "", os.Stdin, stdout, os.Stderr)
}
