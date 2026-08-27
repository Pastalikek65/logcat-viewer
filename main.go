package main

import (
	"bufio"
	"fmt"
	"os"
	"os/exec"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/spf13/cobra"
)

var version = "0.1.0"

type model struct {
	lines []string
	filter string
	cursor int
}

func (m model) Init() tea.Cmd { return nil }
func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "q","ctrl+c": return m, tea.Quit
		case "j","down": if m.cursor < len(m.lines)-1 { m.cursor++ }
		case "k","up": if m.cursor>0 { m.cursor-- }
		case "/": m.filter = ""
		}
	}
	return m, nil
}
func (m model) View() string {
	style := lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("99")).Padding(0,1)
	s := style.Render(" logcat-viewer — Termux ") + "\n"
	for i,l := range m.lines {
		if m.filter != "" && !strings.Contains(strings.ToLower(l), strings.ToLower(m.filter)) { continue }
		prefix:="  "
		if i==m.cursor { prefix="> " }
		s += prefix + l + "\n"
		if i>20 { s+="  ...\n"; break }
	}
	s += "\n[j/k] nav [q] quit\n"
	return s
}

func main() {
	root := &cobra.Command{Use: "logcat-viewer", Short: "TUI viewer for Android logcat — Termux", Version: version, RunE: func(cmd *cobra.Command, args []string) error {
		lines := fetchLogcat()
		m := model{lines: lines}
		p := tea.NewProgram(m, tea.WithAltScreen())
		_, err := p.Run()
		return err
	}}
	if err := root.Execute(); err != nil { os.Exit(1) }
}

func fetchLogcat() []string {
	// try logcat -d (needs READ_LOGS), fallback to dmesg, fallback to sample
	for _, c := range [][]string{{"logcat","-d","-t","100"}, {"dmesg"}, {"ps","aux"}} {
		cmd := exec.Command(c[0], c[1:]...)
		out, err := cmd.CombinedOutput()
		if err==nil && len(out)>0 {
			var lines []string
			sc := bufio.NewScanner(strings.NewReader(string(out)))
			for sc.Scan() {
				lines = append(lines, sc.Text())
				if len(lines)>=200 { break }
			}
			if len(lines)>0 { return lines }
		}
	}
	return []string{"no logcat — try: logcat -d (needs permission) or dmesg", "sample: 08-27 10:00:00.000 I/ActivityManager: Start proc"}
}

func init() { _ = fmt.Sprintf }
