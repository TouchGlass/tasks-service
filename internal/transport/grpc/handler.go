package grpc

import (
	"context"
	"fmt"
	taskpb "github.com/TouchGlass/project-protos/proto/task"
	userpb "github.com/TouchGlass/project-protos/proto/user"
	"github.com/TouchGlass/tasks-service/internal/task"
	"strconv"
)

type Handler struct {
	svc        task.TaskService
	userClient userpb.UserServiceClient
	taskpb.UnimplementedTaskServiceServer
}

func NewHandler(svc task.TaskService, uc userpb.UserServiceClient) *Handler {
	return &Handler{svc: svc, userClient: uc}
}

func (h *Handler) CreateTask(ctx context.Context, req *taskpb.CreateTaskRequest) (*taskpb.CreateTaskResponse, error) {
	if _, err := h.userClient.GetUser(ctx, &userpb.GetUserRequest{Id: req.UserId}); err != nil {
		return nil, fmt.Errorf("user %d not found: %w", req.UserId, err)
	}

	err, t := h.svc.CreateTask(task.Task{
		WhatIsTheTask: req.Title,
		UserID:        uint(req.UserId),
		IsDone:        req.IsDone,
	})
	if err != nil {
		return nil, err
	}
	return &taskpb.CreateTaskResponse{
		Task: &taskpb.Task{
			Id:     uint32(t.ID),
			UserId: uint32(t.UserID),
			Title:  t.WhatIsTheTask,
			IsDone: t.IsDone,
		},
	}, nil
}

func (h *Handler) GetTask(ctx context.Context, req *taskpb.GetTaskRequest) (*taskpb.Task, error) {
	id := req.Id
	strId := strconv.Itoa(int(id))
	task, err := h.svc.GetTaskByID(strId)
	if err != nil {
		return nil, err
	}

	resp := &taskpb.Task{
		Id:     uint32(task.ID),
		UserId: uint32(task.UserID),
		Title:  task.WhatIsTheTask,
		IsDone: task.IsDone,
	}
	return resp, nil
}

func (h *Handler) ListTasks(ctx context.Context, req *taskpb.ListTasksRequest) (*taskpb.ListTasksResponse, error) {
	tasks, err := h.svc.GetTasks()
	if err != nil {
		return nil, err
	}

	resp := make([]*taskpb.Task, 0, len(tasks))

	for _, task := range tasks {
		resp = append(resp, &taskpb.Task{
			Id:     uint32(task.ID),
			UserId: uint32(task.UserID),
			Title:  task.WhatIsTheTask,
			IsDone: task.IsDone,
		})
	}

	return &taskpb.ListTasksResponse{
		Tasks: resp,
	}, nil
}

func (h *Handler) ListTasksByUser(ctx context.Context, req *taskpb.ListTasksByUserRequest) (*taskpb.ListTasksResponse, error) {
	strUserId := strconv.Itoa(int(req.UserId))

	tasks, err := h.svc.GetTasksByUserID(strUserId)
	if err != nil {
		return nil, err
	}

	resp := make([]*taskpb.Task, 0, len(tasks))
	for _, task := range tasks {
		resp = append(resp, &taskpb.Task{
			Id:     uint32(task.ID),
			UserId: uint32(task.UserID),
			Title:  task.WhatIsTheTask,
			IsDone: task.IsDone,
		})
	}
	return &taskpb.ListTasksResponse{Tasks: resp}, nil
}

func (h *Handler) UpdateTask(ctx context.Context, req *taskpb.UpdateTaskRequest) (*taskpb.UpdateTaskResponse, error) {
	if _, err := h.userClient.GetUser(ctx, &userpb.GetUserRequest{Id: req.UserId}); err != nil {
		return nil, fmt.Errorf("user %d not found: %w", req.UserId, err)
	}

	strId := strconv.Itoa(int(req.Id))

	t, err := h.svc.UpdateTask(strId, task.Task{
		WhatIsTheTask: req.Title,
		IsDone:        req.IsDone,
	})
	if err != nil {
		return nil, err
	}

	return &taskpb.UpdateTaskResponse{
		Task: &taskpb.Task{
			Id:     uint32(t.ID),
			UserId: uint32(t.UserID),
			Title:  t.WhatIsTheTask,
			IsDone: t.IsDone,
		},
	}, nil
}

func (h *Handler) DeleteTask(ctx context.Context, req *taskpb.DeleteTaskRequest) (*taskpb.DeleteTaskResponse, error) {
	strId := strconv.Itoa(int(req.Id))
	if err := h.svc.DeleteTaskByID(strId); err != nil {
		return nil, err
	}

	return &taskpb.DeleteTaskResponse{Success: true}, nil
}
