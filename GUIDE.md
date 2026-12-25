# Build Bobalist: a beginner's Go guide

This guide walks through the ideas behind the Bobalist terminal to-do app. You
do not need prior Go experience. Keep `main.go` open and try each step in order.

## 1. Prepare the project

Open PowerShell in the project folder. The project already has a `go.mod` file,
which names the module and lists its dependencies. The app imports two
libraries:

- **Bubble Tea** runs the terminal app and sends it keyboard events.
- **Bubbles** provides the ready-made text input field.

If you are setting up a fresh copy of the project, these commands add the
libraries and make sure the dependency files are up to date:

```powershell
go get charm.land/bubbletea/v2 charm.land/bubbles/v2
go mod tidy
```

You only run `go mod init bobalist` once, when starting a project that does not
yet have a `go.mod`.

## 2. Start with a Go program

Every executable Go program starts with:

```go
package main

func main() {
    // The program starts here.
}
```

`package main` tells Go this package builds into a runnable program. `main` is
the function Go runs first.

Imports make code from other packages available. This app uses:

```go
import (
    "fmt"
    "os"
    "strings"

    "charm.land/bubbles/v2/textinput"
    tea "charm.land/bubbletea/v2"
)
```

`fmt` formats text, `os` lets the program report errors and exit with an error
code, and `strings` helps clean up task titles. The two Charm libraries provide
the text field and terminal-app framework. The name `tea` is a short local
alias for the Bubble Tea package. Go reports an error if you import a package
but do not use it.

## 3. Describe one task

The app needs to remember a task's text and whether it is complete:

```go
type task struct {
    title  string
    marked bool
}
```

`type task struct` defines a new kind of value. A `struct` groups related
fields. Here, `title` is a string and `marked` is a boolean (`true` or `false`).
For example:

```go
task{title: "Buy milk", marked: false}
```

The fields start with lowercase letters, so they are private to this Go
package. That is fine because the app uses them only inside `main.go`.

## 4. Describe the whole app's state

Bubble Tea apps keep their current state in a **model**:

```go
type model struct {
    textInput textinput.Model
    tasks     []task
    cursor    int
    message   string
}
```

- `textInput` stores the text field's current value and focus.
- `tasks` is a **slice**: a list that can grow or shrink.
- `cursor` says which row is selected.
- `message` holds a short explanation to show, such as why a task was not added.

The cursor has a useful rule: `0` means the text input is selected; `1` through
`len(tasks)` mean a task row is selected. This reserves one cursor position for
the input field.

## 5. Set up the first model

`initialModel` creates the state the app starts with:

```go
func initialModel() model {
    ti := textinput.New()
    ti.Placeholder = "Enter a task"
    ti.SetVirtualCursor(false)
    ti.Focus()

    return model{
        textInput: ti,
        cursor: 0,
    }
}
```

`textinput.New()` makes a text field. The placeholder is the hint shown while
the field is empty. `Focus()` makes it ready to receive typing. The returned
model starts with an empty task list and cursor `0`, so the input is selected.
Starting empty means you can add your own tasks immediately.

`len(m.tasks)` means “how many tasks are in the slice.” At startup it is `0`.
Slice positions themselves start at zero: if there are three tasks, they are
at positions `0`, `1`, and `2`.

## 6. Learn Bubble Tea's three methods

Bubble Tea uses a pattern often called **Model-Update-View**:

1. **Model**: the state (`model`).
2. **Update**: receive an event and change the state.
3. **View**: turn the state into text to display.

The model provides these methods:

```go
func (m model) Init() tea.Cmd {
    return nil
}

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
    // Handle an event and return the updated model.
}

func (m model) View() tea.View {
    // Return the screen to display.
}
```

`Init` runs at startup. `nil` means there is no startup action to perform.
`Update` receives messages, such as key presses. `View` is called to draw the
screen again after the state changes. A `tea.Cmd` is an optional action Bubble
Tea can run; `tea.Quit` is the command that ends the app.

## 7. Handle keys and move the cursor

Inside `Update`, the app first checks whether the message is a key press:

```go
switch msg := msg.(type) {
case tea.KeyPressMsg:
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
    }
}
```

`msg.(type)` asks what kind of event arrived. The inner `switch` checks which
key it was. The two `if` statements keep the cursor within its valid range:

```text
0 <= cursor <= number of tasks
```

For three tasks, valid cursor values are `0`, `1`, `2`, and `3`. Pressing Up
at `0` does nothing. Pressing Down at `3` does nothing. These boundary checks
prevent the cursor from pointing at a row that does not exist.

The `++` operator adds one; `--` subtracts one. In Go, `m.cursor++` is a
statement, not an expression.

## 8. Convert the selected row to a task position

The input uses cursor `0`, so task rows begin at cursor `1`. To find the slice
position of the selected task, subtract one:

```go
taskIndex := m.cursor - 1
```

For example, cursor `1` selects slice position `0`, cursor `2` selects
position `1`, and cursor `3` selects position `2`. This is why task actions
first check `m.cursor > 0`: otherwise subtracting one would produce `-1`,
which is not a valid slice position.

## 9. Mark and unmark a task

The space-key behavior is:

```go
case "space":
    if m.cursor > 0 {
        m.tasks[m.cursor-1].marked = !m.tasks[m.cursor-1].marked
    }
```

`!` means “not.” If `marked` is `false`, `!false` is `true`; if it is `true`,
`!true` is `false`. Pressing Space therefore toggles the selected task between
incomplete and complete. The cursor check makes Space do nothing while the
input is selected.

## 10. Delete a task

The delete behavior combines the parts of the slice before and after the
selected task:

```go
case "d":
    if m.cursor > 0 {
        i := m.cursor - 1
        m.tasks = append(m.tasks[:i], m.tasks[i+1:]...)
        m.cursor--
    }
```

Suppose the slice is `[A, B, C]` and `i` is `1` (task B):

- `m.tasks[:i]` is `[A]`, everything before B.
- `m.tasks[i+1:]` is `[C]`, everything after B.
- `append` joins them into `[A, C]`.

The `...` passes each item from the second slice to `append`. After deleting,
the cursor moves up one row. Deleting the last task therefore selects the
previous row; deleting the first task returns the cursor to the input.

## 11. Add a task

When Enter is pressed while cursor `0` selects the input, the app reads the
input's value and appends a new task:

```go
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
```

`strings.TrimSpace` removes spaces, tabs, and newlines from the start and end.
If nothing remains, the app displays a message instead of adding a blank task.
Otherwise, `append` adds the new, unmarked task. Its result must be assigned
back to `m.tasks` because `append` returns the updated slice. `SetValue("")`
clears the input for the next task.

## 12. Keep the input focused only on its row

After handling a key, `Update` changes the text field's focus:

```go
if m.cursor == 0 {
    m.textInput.Focus()
} else {
    m.textInput.Blur()
}

m.textInput, cmd = m.textInput.Update(msg)
return m, cmd
```

When the cursor is `0`, typing goes into the text field. On a task row, the
field is blurred. `textInput.Update(msg)` gives the text-input component a
chance to process the event, and the returned text-input model is saved back
into `m.textInput`.

`Update` returns two things: the changed model and an optional command. The
outer Bubble Tea program uses them to update the app and run any requested
action.

## 13. Draw the screen

`View` builds the text shown in the terminal. For each task, it decides which
cursor and completion marker to display:

```go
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
```

`range` visits each task. It gives `i`, the zero-based slice position, and
`task`, the task value. The display number is `i+1` because people usually
number lists starting at `1`, not `0`.

The selected-row check is `m.cursor == i+1` for the same reason: cursor `0` is
reserved for the input. `fmt.Sprintf` combines values into a formatted string.
The result might look like:

```text
TODO
Enter a task
   1. [ ] Task 1
 > 2. [x] Task 2
   3. [ ] Task 3
Enter: add | Up/Down: move | Space: toggle | d: delete | Ctrl+C: quit
```

The complete view is returned as a Bubble Tea view:

```go
return tea.NewView("TODO\n" + m.textInput.View() + s +
    "\nEnter: add | Up/Down: move | Space: toggle | d: delete | Ctrl+C: quit")
```

`\n` means “start a new line.” `m.textInput.View()` asks the text-input
component to draw itself. If there are no tasks, the app shows “No tasks yet.”
The `message` field is added to the screen when the app needs to explain
something, such as rejecting a blank task.

## 14. Start the Bubble Tea program and report errors

The `main` function creates the starting model, runs Bubble Tea, and reports
any error:

```go
func main() {
    p := tea.NewProgram(initialModel())
    if _, err := p.Run(); err != nil {
        fmt.Fprintf(os.Stderr, "Error running Bobalist: %v\n", err)
        os.Exit(1)
    }
}
```

`p.Run()` starts the interactive terminal program. It returns a final model and
an error; `_` means this app does not need the final model. If an error occurs,
it is printed to standard error (`os.Stderr`) and `os.Exit(1)` ends the process
with a nonzero status, which signals failure to the operating system.

## 15. Run and try the app

From the project folder:

```powershell
go mod tidy
go run .
```

`go run .` builds and runs the current Go package. It is different from
`go run go`, which asks Go to run a package named `go`.

Try these actions:

1. Type a task while the input is selected.
2. Press Enter to add it.
3. Try pressing Enter with an empty input; the app should show a message and
   should not add a blank task.
4. Use Up and Down to move between the input and tasks.
5. Select a task and press Space to mark or unmark it.
6. Select a task and press `d` to delete it.
7. Press Ctrl+C to exit.

To check that the code compiles:

```powershell
go test ./...
```

This command runs the tests for adding trimmed task titles, rejecting blank
ones, and deleting the selected task. It also compiles the app.

## Go ideas to remember

- A **variable** has a name and a value, such as `cursor := 0`.
- `:=` creates a new local variable and asks Go to infer its type.
- `=` assigns a value to a variable that already exists.
- A **function** performs work; a **method** is a function attached to a type.
- A **slice** is a resizable list. Its first index is `0`.
- `if` runs code only when its condition is true.
- `switch` chooses a branch based on a value.
- `return` sends a function's result back to its caller.
- `nil` means “no value” for certain Go types, including optional commands.
- A `bool` can only be `true` or `false`.

This first version keeps tasks only in memory. They disappear when you exit;
saving them to a file can be a future feature.
