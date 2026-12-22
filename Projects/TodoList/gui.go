package main

import (
	"encoding/json/jsontext"
	"encoding/json/v2"
	"fmt"
	"os"
	"slices"
	"strings"

	_ "github.com/gogpu/gg/gpu"
	"github.com/gogpu/gogpu"
	"github.com/gogpu/ui/app"
	"github.com/gogpu/ui/core/button"
	"github.com/gogpu/ui/core/listview"
	"github.com/gogpu/ui/core/textfield"
	"github.com/gogpu/ui/desktop"
	"github.com/gogpu/ui/primitives"
	"github.com/gogpu/ui/state"
	"github.com/gogpu/ui/theme/material3"
	"github.com/gogpu/ui/widget"
)

func runTodoGUI(path string, todos []TodoList) error {
	m3 := material3.New(widget.Hex(0x6750A4))
	gogpuApp := gogpu.NewApp(gogpu.DefaultConfig().
		WithTitle("Todo List").
		WithSize(640, 520))

	uiApp := app.New(
		app.WithWindowProvider(gogpuApp),
		app.WithPlatformProvider(gogpuApp),
		app.WithEventSource(gogpuApp.EventSource()),
		app.WithTheme(m3.AsTheme()),
	)

	input := state.NewSignal("")
	taskCount := state.NewSignal(len(todos))
	selectedIndex := state.NewSignal(-1)
	canDelete := state.NewSignal(false)
	status := state.NewSignal("Add a task to get started.")

	save := func(updated []TodoList) error {
		encoded, err := json.Marshal(updated, jsontext.Multiline(true), jsontext.WithIndent("\t"))
		if err != nil {
			return fmt.Errorf("encode todo list: %w", err)
		}
		if err := os.WriteFile(path, encoded, 0644); err != nil {
			return fmt.Errorf("save todo list: %w", err)
		}
		return nil
	}

	addTask := func(task string) {
		task = strings.TrimSpace(task)
		if task == "" {
			status.Set("Enter a task before adding it.")
			return
		}

		encoded, err := addContenttoTodoList(todos, task)
		if err != nil {
			status.Set(fmt.Sprintf("Could not add task: %v", err))
			return
		}
		if err := os.WriteFile(path, encoded, 0644); err != nil {
			status.Set(fmt.Sprintf("Could not save task: %v", err))
			return
		}

		todos = append(todos, TodoList{Index: len(todos) + 1, Todo: task})
		todos = *sortTodoList(todos)
		input.Set("")
		taskCount.Set(len(todos))
		selectedIndex.Set(-1)
		canDelete.Set(false)
		status.Set("Task added.")
	}

	tasks := listview.New(
		listview.ItemCountSignal(taskCount),
		listview.FixedItemHeight(44),
		listview.SelectionModeOpt(listview.SelectionSingle),
		listview.SelectedIndexSignal(selectedIndex),
		listview.PainterOpt(material3.ListViewPainter{Theme: m3}),
		listview.BuildItem(func(ctx listview.ItemContext) widget.Widget {
			if ctx.Index >= len(todos) {
				return primitives.Text("")
			}
			return primitives.Text(fmt.Sprintf("%d. %s", ctx.Index+1, todos[ctx.Index].Todo)).
				FontSize(16).
				Color(m3.OnSurface())
		}),
		listview.Divider(true),
		listview.OnSelectionChange(func(index int) {
			selectedIndex.Set(index)
			canDelete.Set(index >= 0 && index < len(todos))
		}),
	)

	inputField := textfield.New(
		textfield.Placeholder("What needs to be done?"),
		textfield.ValueSignal(input),
		textfield.PainterOpt(material3.TextFieldPainter{Theme: m3}),
		textfield.OnSubmit(addTask),
	)

	root := primitives.VBox(
		primitives.Text("My Todo List").
			FontSize(28).
			Bold().
			Color(m3.OnSurface()),
		primitives.HBox(
			inputField,
			button.New(
				button.Text("Add task"),
				button.PainterOpt(material3.ButtonPainter{Theme: m3}),
				button.OnClick(func() { addTask(input.Get()) }),
			),
		).Gap(12),
		primitives.Box(tasks).
			Height(320).
			Rounded(8).
			Background(widget.RGBA8(255, 255, 255, 255)).
			BorderStyle(1, widget.RGBA8(218, 218, 218, 255)),
		primitives.HBox(
			button.New(
				button.Text("Delete selected"),
				button.DisabledFn(func() bool { return !canDelete.Get() }),
				button.PainterOpt(material3.ButtonPainter{Theme: m3}),
				button.OnClick(func() {
					index := selectedIndex.Get()
					if index < 0 || index >= len(todos) {
						status.Set("Select a task to delete.")
						return
					}

					updated := slices.Delete(slices.Clone(todos), index, index+1)
					updated = *sortTodoList(updated)
					if err := save(updated); err != nil {
						status.Set(fmt.Sprintf("Could not delete task: %v", err))
						return
					}

					todos = updated
					taskCount.Set(len(todos))
					selectedIndex.Set(-1)
					canDelete.Set(false)
					status.Set("Task deleted.")
				}),
			),
			primitives.Text("").ContentSignal(status.AsReadonly()).FontSize(14),
		).Gap(16),
	).
		Padding(24).
		Gap(16).
		Background(widget.RGBA8(248, 247, 250, 255))

	uiApp.SetRoot(root)
	return desktop.Run(gogpuApp, uiApp)
}
