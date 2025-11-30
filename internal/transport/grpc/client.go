package grpc

import (
	userpb "github.com/TouchGlass/project-protos/proto/user"
	"google.golang.org/grpc"
	"log"
)

func NewUserClient(addr string) (userpb.UserServiceClient, *grpc.ClientConn, error) {
	conn, err := grpc.Dial(addr, grpc.WithInsecure())
	if err != nil {
		log.Printf("failed to connect to Users service: %v", err)
		return nil, nil, err
	}

	client := userpb.NewUserServiceClient(conn)
	return client, conn, nil
}
