package main

import (
	"fmt"
	"github.com/TouchGlass/tasks-service/internal/database"
	"github.com/TouchGlass/tasks-service/internal/task"
	transportgrpc "github.com/TouchGlass/tasks-service/internal/transport/grpc"
	"log"
)

func main() {
	database, err := database.InitDB()
	if err != nil {
		log.Fatalf("Error connecting to database: %v", err)
	}
	fmt.Println("gRPC сервер запущен на :50052")

	repo := task.NewTaskRepository(database)
	svc := task.NewTaskService(repo)

	userClient, conn, err := transportgrpc.NewUserClient("localhost:50051")
	defer conn.Close()
	if err != nil {
		log.Fatalf("failed to connect to users: %v", err)
	}

	if err := transportgrpc.RunGRPC(svc, userClient); err != nil {
		log.Fatalf("Tasks gRPC server error: %v", err)
	}
}
