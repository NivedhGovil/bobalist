package main

import (
	"fmt"
	"os"
	"strings"

	"charm.land/bubbles/v2/textinput"
	tea "charm.land/bubbletea/v2"
)

type task struct {
	title  string
	marked bool
}

type model struct {
	textInput textinput.Model
	tasks     []task
	cursor    int
	message   string
}

func initialModel() model {
	ti := textinput.New()
	ti.Placeholder = "Enter a task"
	ti.SetVirtualCursor(false)
	ti.Focus()

	return model{
		textInput: ti,
		cursor:    0,
	}
}

func (model) Init() tea.Cmd {
	return nil
}

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	var cmd tea.Cmd

	switch msg := msg.(type) {
	case tea.KeyPressMsg:
		m.message = ""
		switch msg.String() {
		case "ctrl+c":
			return m, tea.Quit
		case "up":
			if m.cursor > 0 {
				m.cursor--
			}
		case "down":
			if m.cursor < len(m.tasks) {
				m.cursor++
			}
		case "space":
			if m.cursor > 0 {
				m.tasks[m.cursor-1].marked = !m.tasks[m.cursor-1].marked
			}
		case "d":
			if m.cursor > 0 {
				i := m.cursor - 1
				m.tasks = append(m.tasks[:i], m.tasks[i+1:]...)
				m.cursor--
			}
		case "enter":
			if m.cursor == 0 {
				title := strings.TrimSpace(m.textInput.Value())
				if title == "" {
					m.message = "Please enter a task first."
					m.textInput.SetValue("")
				} else {
					m.tasks = append(m.tasks, task{title: title})
					m.textInput.SetValue("")
				}
			}
		}
	}

	if m.cursor == 0 {
		m.textInput.Focus()
	} else {
		m.textInput.Blur()
	}

	m.textInput, cmd = m.textInput.Update(msg)
	return m, cmd
}

func (m model) View() tea.View {
	s := ""
	if len(m.tasks) == 0 {
		s = "\nNo tasks yet."
	}
	for i, task := range m.tasks {
		c := " "
		if m.cursor == i+1 {
			c = ">"
		}
		mark := "[ ]"
		if task.marked {
			mark = "[x]"
		}
		s += fmt.Sprintf("\n %s %d. %s %s", c, i+1, mark, task.title)
	}
	if m.message != "" {
		s += "\n" + m.message
	}
	return tea.NewView("TODO\n" + m.textInput.View() + s + "\nEnter: add | Up/Down: move | Space: toggle | d: delete | Ctrl+C: quit")
}

func main() {
	p := tea.NewProgram(initialModel())
	if _, err := p.Run(); err != nil {
		fmt.Fprintf(os.Stderr, "Error running Bobalist: %v\n", err)
		os.Exit(1)
	}
}
