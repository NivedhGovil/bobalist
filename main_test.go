package main

import (
	"testing"

	tea "charm.land/bubbletea/v2"
)

func TestEnterAddsTrimmedTask(t *testing.T) {
	m := initialModel()
	m.textInput.SetValue("  buy milk  ")

	updated, _ := m.Update(tea.KeyPressMsg(tea.Key{Code: tea.KeyEnter}))
	got := updated.(model)

	if len(got.tasks) != 1 || got.tasks[0].title != "buy milk" {
		t.Fatalf("tasks = %#v, want one task titled %q", got.tasks, "buy milk")
	}
	if got.textInput.Value() != "" {
		t.Fatalf("text input = %q, want it cleared", got.textInput.Value())
	}
}

func TestEnterRejectsBlankTask(t *testing.T) {
	m := initialModel()
	m.textInput.SetValue("   ")

	updated, _ := m.Update(tea.KeyPressMsg(tea.Key{Code: tea.KeyEnter}))
	got := updated.(model)

	if len(got.tasks) != 0 {
		t.Fatalf("got %d tasks, want none", len(got.tasks))
	}
	if got.message == "" {
		t.Fatal("expected a message explaining that the task is blank")
	}
}

func TestDeleteSelectedTask(t *testing.T) {
	m := initialModel()
	m.tasks = []task{{title: "first"}, {title: "second"}}
	m.cursor = 2

	updated, _ := m.Update(tea.KeyPressMsg(tea.Key{Code: 'd', Text: "d"}))
	got := updated.(model)

	if len(got.tasks) != 1 || got.tasks[0].title != "first" {
		t.Fatalf("tasks = %#v, want only the first task", got.tasks)
	}
	if got.cursor != 1 {
		t.Fatalf("cursor = %d, want 1", got.cursor)
	}
}
