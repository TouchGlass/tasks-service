package task

import (
	"errors"
	"strings"
)

type TaskService interface {
	CreateTask(task Task) (error, Task)

	GetTasks() ([]Task, error)
	GetTaskByID(id string) (Task, error)
	GetTasksByUserID(userId string) ([]Task, error)

	UpdateTask(id string, task Task) (Task, error)
	DeleteTaskByID(id string) error
}
type taskService struct {
	taskRepo TaskRepository
}

// создание сервиса
func NewTaskService(repo TaskRepository) *taskService {
	return &taskService{taskRepo: repo}
}

func (ts *taskService) TaskCheck(task Task) error {
	trimmed := strings.TrimSpace(task.WhatIsTheTask)

	if trimmed == "" {
		return errors.New("task title cannot be empty")
	}

	if len(trimmed) > 200 {

		return errors.New("task title is too long (maximum is 200 characters)")
	}

	return nil
}

func (ts *taskService) CreateTask(task Task) (error, Task) {
	if err := ts.TaskCheck(task); err != nil {
		return err, Task{}
	}
	createdtask, err := ts.taskRepo.CreateTask(task)
	if err != nil {
		return err, Task{}
	}
	return nil, createdtask
}

func (ts *taskService) GetTasks() ([]Task, error) {
	tasks, err := ts.taskRepo.GetTasks()
	return tasks, err
}

func (ts *taskService) GetTaskByID(id string) (Task, error) {
	return ts.taskRepo.GetTaskByID(id)
}

func (ts *taskService) GetTasksByUserID(userId string) ([]Task, error) {
	tasks, err := ts.taskRepo.GetTasksByUserID(userId)
	if err != nil {
		return nil, err
	}
	return tasks, nil
}

func (ts *taskService) UpdateTask(id string, task Task) (Task, error) {
	var dbtask Task
	dbtask, err := ts.GetTaskByID(id)
	if err != nil {
		return Task{}, err
	}

	if task.WhatIsTheTask != "" {
		dbtask.WhatIsTheTask = task.WhatIsTheTask
	}
	dbtask.IsDone = task.IsDone

	if err := ts.taskRepo.UpdateTask(dbtask); err != nil {
		return Task{}, err
	}

	return dbtask, nil
}

func (ts *taskService) DeleteTaskByID(id string) error {
	return ts.taskRepo.DeleteTaskByID(id)
}
