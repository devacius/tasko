package main

import (
	"bufio"
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

type Task struct {
	ID          int    `json:"id"`
	Name        string `json:"name"`
	Description string `json:"description"`
	Status      string `json:"status"`
	Created     string `json:"created,omitempty"`
}

type State struct {
	Next  int    `json:"next_id"`
	Tasks []Task `json:"tasks"`
}

func load(path string) (State, error) {
	s := State{Next: 1, Tasks: []Task{}}
	data, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return s, nil
	}
	if err != nil {
		return s, err
	}
	data = bytes.TrimSpace(data)
	if len(data) == 0 {
		return s, errors.New("empty task file")
	}
	if data[0] == '[' {
		err = json.Unmarshal(data, &s.Tasks)
	} else {
		s = State{}
		err = json.Unmarshal(data, &s)
	}
	if err != nil {
		return s, err
	}
	if s.Tasks == nil || s.Next < 1 {
		return s, errors.New("invalid task file")
	}
	seen := map[int]bool{}
	for _, t := range s.Tasks {
		if t.ID < 1 || seen[t.ID] || t.ID == int(^uint(0)>>1) {
			return s, errors.New("invalid or duplicate task ID")
		}
		seen[t.ID] = true
		s.Next = max(s.Next, t.ID+1)
	}
	return s, nil
}

func save(path string, s State) error {
	f, err := os.CreateTemp(filepath.Dir(path), ".tasko-*")
	if err != nil {
		return err
	}
	defer os.Remove(f.Name())
	err = json.NewEncoder(f).Encode(s)
	if err == nil {
		err = f.Sync()
	}
	closeErr := f.Close()
	if err != nil {
		return err
	}
	if closeErr != nil {
		return closeErr
	}
	return os.Rename(f.Name(), path)
}

func done(t Task) bool {
	switch strings.ToUpper(strings.TrimSpace(t.Status)) {
	case "DONE", "COMPLETED", "COMPLETE":
		return true
	}
	return false
}

func (s State) full() bool {
	active := 0
	for _, t := range s.Tasks {
		if !done(t) {
			active++
		}
	}
	return active >= 10
}

func (s *State) change(args []string, today string) (Task, error) {
	cmd := args[0]
	var zero Task
	if cmd == "add" {
		if len(args) < 2 || len(args) > 3 || strings.TrimSpace(args[1]) == "" {
			return zero, errors.New("add NAME [DESCRIPTION]")
		}
		if s.full() {
			return zero, errors.New("complete an active task first (limit 10)")
		}
		if s.Next == int(^uint(0)>>1) {
			return zero, errors.New("task ID limit reached")
		}
		t := Task{ID: s.Next, Name: strings.TrimSpace(args[1]), Created: today, Status: "TODO"}
		if len(args) == 3 {
			t.Description = args[2]
		}
		s.Tasks = append(s.Tasks, t)
		s.Next++
		return t, nil
	}
	counts := map[string]int{"complete": 2, "delete": 2, "change_status": 3, "update": 4}
	if counts[cmd] != len(args) {
		return zero, errors.New("expected complete ID, delete ID, change_status ID STATUS or update ID FIELD VALUE")
	}
	id, err := strconv.Atoi(args[1])
	if err != nil {
		return zero, err
	}
	for i, t := range s.Tasks {
		if t.ID != id {
			continue
		}
		switch cmd {
		case "delete":
			s.Tasks = append(s.Tasks[:i], s.Tasks[i+1:]...)
			return t, nil
		case "update":
			switch args[2] {
			case "name":
				t.Name = strings.TrimSpace(args[3])
				if t.Name == "" {
					return zero, errors.New("empty name")
				}
			case "description":
				t.Description = args[3]
			default:
				return zero, errors.New("use name or description")
			}
		case "complete":
			t.Status = "DONE"
		case "change_status":
			status := strings.ToUpper(strings.ReplaceAll(strings.TrimSpace(args[2]), " ", "_"))
			switch status {
			case "COMPLETE", "COMPLETED", "DONE":
				status = "DONE"
			case "TODO", "IN_PROGRESS":
				if done(t) && status != "TODO" {
					return zero, errors.New("reopen as TODO first")
				}
				if done(t) && s.full() {
					return zero, errors.New("active task limit reached")
				}
			default:
				return zero, errors.New("use TODO, IN_PROGRESS or DONE")
			}
			t.Status = status
		}
		s.Tasks[i] = t
		return t, nil
	}
	return zero, fmt.Errorf("task %d not found", id)
}

func run(path string, args []string) (any, error) {
	readOnly := len(args) == 1 && (args[0] == "list" || args[0] == "today")
	if !readOnly {
		if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
			return nil, err
		}
		lock := path + ".lock"
		if err := os.Mkdir(lock, 0700); err != nil {
			return nil, fmt.Errorf("cannot lock task file: %w", err)
		}
		defer os.Remove(lock)
	}
	s, err := load(path)
	if err != nil {
		return nil, err
	}
	today := time.Now().Format(time.DateOnly)
	if readOnly {
		if args[0] == "list" {
			return s.Tasks, nil
		}
		tasks := []Task{}
		for _, t := range s.Tasks {
			if t.Created == today && !done(t) {
				tasks = append(tasks, t)
			}
		}
		return tasks, nil
	}
	t, err := s.change(args, today)
	if err != nil {
		return nil, err
	}
	if err = save(path, s); err != nil {
		return nil, err
	}
	return t, nil
}

func main() {
	path := os.Getenv("TASKO_FILE")
	if path == "" {
		path = "tasks.json"
	}
	args := os.Args[1:]
	if len(args) > 0 && args[0] == "--json" {
		args = args[1:]
	}
	output := json.NewEncoder(os.Stdout)
	if len(args) > 0 {
		result, err := run(path, args)
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		if err = output.Encode(result); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		return
	}
	prompts := map[string][]string{"add": {"Name", "Description"}, "update": {"ID", "Field", "Value"}, "delete": {"ID"}, "change_status": {"ID", "Status"}, "complete": {"ID"}}
	scanner := bufio.NewScanner(os.Stdin)
	for {
		fmt.Print("add / list / today / complete / change_status / update / delete / exit > ")
		if !scanner.Scan() {
			return
		}
		cmd := strings.ToLower(strings.TrimSpace(scanner.Text()))
		if cmd == "exit" {
			return
		}
		args = []string{cmd}
		for _, label := range prompts[cmd] {
			fmt.Print(label + ": ")
			if !scanner.Scan() {
				return
			}
			args = append(args, strings.TrimSpace(scanner.Text()))
		}
		result, err := run(path, args)
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			continue
		}
		output.Encode(result)
	}
}
