package main

import (
	"context"
	"io"
	"log"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"

	pb "go-python-grpc-demo/proto"
)

func main() {
	// 连接到Python服务器
	conn, err := grpc.Dial("localhost:50052", grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		log.Fatalf("did not connect: %v", err)
	}
	defer conn.Close()

	// 测试UserService
	userClient := pb.NewUserServiceClient(conn)
	
	// 创建用户
	log.Println("=== Creating users via Python server ===")
	createResp, err := userClient.CreateUser(context.Background(), &pb.CreateUserRequest{
		Name:  "Go Client",
		Email: "go@client.com",
		Age:   30,
	})
	if err != nil {
		log.Printf("CreateUser failed: %v", err)
	} else {
		log.Printf("Created user: %+v", createResp.User)
	}

	// 获取用户
	log.Println("=== Getting user from Python server ===")
	getResp, err := userClient.GetUser(context.Background(), &pb.GetUserRequest{Id: createResp.User.Id})
	if err != nil {
		log.Printf("GetUser failed: %v", err)
	} else {
		log.Printf("Got user: %+v", getResp.User)
	}

	// 列出用户
	log.Println("=== Listing users from Python server ===")
	listResp, err := userClient.ListUsers(context.Background(), &pb.ListUsersRequest{Limit: 10})
	if err != nil {
		log.Printf("ListUsers failed: %v", err)
	} else {
		for _, user := range listResp.Users {
			log.Printf("User: %+v", user)
		}
	}

	// 测试HelloService
	helloClient := pb.NewHelloServiceClient(conn)
	
	log.Println("=== Saying hello to Python server ===")
	helloResp, err := helloClient.SayHello(context.Background(), &pb.HelloRequest{Name: "Go Client"})
	if err != nil {
		log.Printf("SayHello failed: %v", err)
	} else {
		log.Printf("Response: %s", helloResp.Message)
	}

	// 测试流式调用
	log.Println("=== Testing streaming from Python server ===")
	stream, err := helloClient.SayHelloStream(context.Background(), &pb.HelloRequest{Name: "Go Stream"})
	if err != nil {
		log.Printf("SayHelloStream failed: %v", err)
	} else {
		for {
			resp, err := stream.Recv()
			if err == io.EOF {
				log.Println("All stream messages received")
				break
			}
			if err != nil {
				log.Printf("Stream error: %v", err)
				break
			}
			log.Printf("Stream response: %s", resp.Message)
		}
	}
}