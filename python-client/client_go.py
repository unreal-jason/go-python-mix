import sys
import os
sys.path.insert(0, os.path.abspath(os.path.join(os.path.dirname(__file__), '..')))
sys.path.insert(0, os.path.abspath(os.path.join(os.path.dirname(__file__), '..', 'proto')))

import user_service_pb2
import user_service_pb2_grpc

import grpc
import logging

logging.basicConfig(level=logging.INFO)
logger = logging.getLogger(__name__)

def run_go_client():
    # 连接到Go服务器
    channel = grpc.insecure_channel('localhost:50051')
    
    try:
        # 测试UserService
        user_stub = user_service_pb2_grpc.UserServiceStub(channel)
        
        # 创建用户
        logger.info("=== Creating users via Go server ===")
        create_response = user_stub.CreateUser(
            user_service_pb2.CreateUserRequest(
                name="Python Client",
                email="python@client.com",
                age=25
            )
        )
        logger.info(f"Created user: {create_response.user}")
        
        # 获取用户
        logger.info("=== Getting user from Go server ===")
        get_response = user_stub.GetUser(
            user_service_pb2.GetUserRequest(id=create_response.user.id)
        )
        logger.info(f"Got user: {get_response.user}")
        
        # 列出用户
        logger.info("=== Listing users from Go server ===")
        list_response = user_stub.ListUsers(
            user_service_pb2.ListUsersRequest(limit=10)
        )
        for user in list_response.users:
            logger.info(f"User: {user}")
        
        # 测试HelloService
        hello_stub = user_service_pb2_grpc.HelloServiceStub(channel)
        
        logger.info("=== Saying hello to Go server ===")
        hello_response = hello_stub.SayHello(
            user_service_pb2.HelloRequest(name="Python Client")
        )
        logger.info(f"Response: {hello_response.message}")
        
        # 测试流式调用
        logger.info("=== Testing streaming from Go server ===")
        stream_responses = hello_stub.SayHelloStream(
            user_service_pb2.HelloRequest(name="Python Stream")
        )
        for response in stream_responses:
            logger.info(f"Stream response: {response.message}")
            
    except grpc.RpcError as e:
        logger.error(f"RPC failed: {e.code()} - {e.details()}")
    finally:
        channel.close()

if __name__ == '__main__':
    run_go_client()