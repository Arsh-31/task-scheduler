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
	tasks := []Task{} // task slice
	task1 := Task{"one", time.Now().Add(5 * time.Second), func() {
		fmt.Println("Task 1 is executing!!")
	}}

	task2 := Task{"two", time.Now(), func() {
		fmt.Println("Task 2 is executing!!")
	}}

	task3 := Task{"three", time.Now().Add(2 * time.Second), func() {
		fmt.Println("Task 3 is xcecuting!!")
	}}

	tasks = append(tasks, task1, task2, task3) // adding tasks to the 'tasks' slice

	// fmt.Println(tasks)

	var nextTask Task
	for len(tasks) > 0 {
		nextTask, tasks = getNextTask(tasks)

		fmt.Println("\nNext task: ", nextTask.ID)

		time.Sleep(time.Until(nextTask.ExecuteAt))
		nextTask.Job()
	}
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
