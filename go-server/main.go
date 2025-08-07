package main

import (
	"context"
	"fmt"
	"log"
	"net"
	"sync"

	"google.golang.org/grpc"
	"google.golang.org/grpc/reflection"

	pb "go-python-grpc-demo/proto"
)

// 实现UserService
var users = make(map[string]*pb.User)
var usersMutex sync.RWMutex
var userIDCounter = 1

type server struct {
	pb.UnimplementedUserServiceServer
	pb.UnimplementedHelloServiceServer
}

func (s *server) GetUser(ctx context.Context, req *pb.GetUserRequest) (*pb.GetUserResponse, error) {
	usersMutex.RLock()
	defer usersMutex.RUnlock()
	
	user, exists := users[req.Id]
	if !exists {
		return &pb.GetUserResponse{User: nil}, fmt.Errorf("user not found")
	}
	
	return &pb.GetUserResponse{User: user}, nil
}

func (s *server) CreateUser(ctx context.Context, req *pb.CreateUserRequest) (*pb.CreateUserResponse, error) {
	usersMutex.Lock()
	defer usersMutex.Unlock()
	
	user := &pb.User{
		Id:    fmt.Sprintf("user-%d", userIDCounter),
		Name:  req.Name,
		Email: req.Email,
		Age:   req.Age,
	}
	
	users[user.Id] = user
	userIDCounter++
	
	log.Printf("Created user: %+v", user)
	return &pb.CreateUserResponse{User: user}, nil
}

func (s *server) ListUsers(ctx context.Context, req *pb.ListUsersRequest) (*pb.ListUsersResponse, error) {
	usersMutex.RLock()
	defer usersMutex.RUnlock()
	
	var userList []*pb.User
	for _, user := range users {
		userList = append(userList, user)
		if req.Limit > 0 && len(userList) >= int(req.Limit) {
			break
		}
	}
	
	return &pb.ListUsersResponse{Users: userList}, nil
}

func (s *server) SayHello(ctx context.Context, req *pb.HelloRequest) (*pb.HelloResponse, error) {
	message := fmt.Sprintf("Hello %s! This is Go server", req.Name)
	log.Printf("Received hello request from: %s", req.Name)
	return &pb.HelloResponse{Message: message}, nil
}

func (s *server) SayHelloStream(req *pb.HelloRequest, stream pb.HelloService_SayHelloStreamServer) error {
	for i := 0; i < 5; i++ {
		message := fmt.Sprintf("Hello %s! Message %d from Go server", req.Name, i+1)
		err := stream.Send(&pb.HelloResponse{Message: message})
		if err != nil {
			return err
		}
	}
	return nil
}

func main() {
	// 初始化一些测试数据
	users["user-1"] = &pb.User{Id: "user-1", Name: "Alice", Email: "alice@example.com", Age: 30}
	users["user-2"] = &pb.User{Id: "user-2", Name: "Bob", Email: "bob@example.com", Age: 25}
	
	lis, err := net.Listen("tcp", ":50051")
	if err != nil {
		log.Fatalf("failed to listen: %v", err)
	}
	
	s := grpc.NewServer()
	pb.RegisterUserServiceServer(s, &server{})
	pb.RegisterHelloServiceServer(s, &server{})
	reflection.Register(s)
	
	log.Println("Go gRPC server starting on port 50051...")
	log.Println("Services available:")
	log.Println("- UserService (GetUser, CreateUser, ListUsers)")
	log.Println("- HelloService (SayHello, SayHelloStream)")
	
	if err := s.Serve(lis); err != nil {
		log.Fatalf("failed to serve: %v", err)
	}
}