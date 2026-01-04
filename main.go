package main

import (
	"fmt"
	"time"
)

type Task struct {
	ID        string
	ExecuteAt time.Time
	Job       func()
}

func main() {
	s := &Scheduler{}

	s.AddTask(Task{"one", time.Now().Add(5 * time.Second), func() {
		fmt.Println("Task 1 is executing!!")
	}})

	s.AddTask(Task{"two", time.Now(), func() {
		fmt.Println("Task 2 is executing!!")
	}})

	s.AddTask(Task{"three", time.Now().Add(2 * time.Second), func() {
		fmt.Println("Task 3 is executing!!")
	}})

	s.Run()
}

func getNextTask(tasks []Task) (Task, []Task) {
	next := tasks[0]

	indexToRemove := 0
	for index, task := range tasks {
		if task.ExecuteAt.Before(next.ExecuteAt) {
			next = task
			indexToRemove = index
		}
	}

	// remove the task from the tasks slice
	tasks = append(tasks[:indexToRemove], tasks[indexToRemove+1:]...)

	// returning tasks because slices are passed by values if if changes are made to data here, they need to be sent back
	return next, tasks
}

type Scheduler struct {
	tasks []Task
}

// separate code so main doesnt halt execution for any task
func (s *Scheduler) Run() {
	for len(s.tasks) > 0 {
		var nextTask Task
		nextTask, s.tasks = getNextTask(s.tasks)

		fmt.Println("\nNext task: ", nextTask.ID)

		wait := time.Until(nextTask.ExecuteAt)
		time.Sleep(wait)

		nextTask.Job()
	}
}

func (s *Scheduler) AddTask(task Task) {
	s.tasks = append(s.tasks, task)
}
