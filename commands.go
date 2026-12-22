package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

func run(args []string) error {
	if len(args) == 0 || args[0] == "help" {
		fmt.Println("daily-tasks add <title> | list [all] | done <id> | delete <id>")
		return nil
	}
	dir, err := os.UserConfigDir()
	if err != nil {
		return err
	}
	path := filepath.Join(dir, "daily-tasks", "tasks.json")
	s, err := load(path)
	if err != nil {
		return err
	}
	today := time.Now().Format("2006-01-02")
	switch args[0] {
	case "add":
		title := strings.TrimSpace(strings.Join(args[1:], " "))
		if title == "" {
			return fmt.Errorf("provide a task title")
		}
		s.Tasks = append(s.Tasks, Task{ID: s.NextID, Title: title, Date: today})
		s.NextID++
	case "list":
		if len(args) > 2 || (len(args) == 2 && args[1] != "all") {
			return fmt.Errorf("usage: list [all]")
		}
		for _, t := range s.Tasks {
			if len(args) == 1 && t.Date != today {
				continue
			}
			mark := " "
			if t.Done {
				mark = "x"
			}
			fmt.Printf("%d [%s] %s %s\n", t.ID, mark, t.Date, t.Title)
		}
		return nil
	case "done", "delete":
		if len(args) != 2 {
			return fmt.Errorf("provide a task ID")
		}
		id, err := strconv.Atoi(args[1])
		if err != nil {
			return fmt.Errorf("invalid task ID")
		}
		found := false
		for i := range s.Tasks {
			if s.Tasks[i].ID != id {
				continue
			}
			found = true
			if args[0] == "done" {
				s.Tasks[i].Done = true
			} else {
				s.Tasks = append(s.Tasks[:i], s.Tasks[i+1:]...)
			}
			break
		}
		if !found {
			return fmt.Errorf("task %d not found", id)
		}
	default:
		return fmt.Errorf("unknown command %q; use help", args[0])
	}
	if err := save(path, s); err != nil {
		return err
	}
	fmt.Println("Saved.")
	return nil
}
