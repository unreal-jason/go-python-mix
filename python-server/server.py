import grpc
from concurrent import futures
import time
import logging
import sys
import os
sys.path.insert(0, os.path.abspath(os.path.join(os.path.dirname(__file__), '..')))
sys.path.insert(0, os.path.abspath(os.path.join(os.path.dirname(__file__), '..', 'proto')))
import user_service_pb2
import user_service_pb2_grpc

logging.basicConfig(level=logging.INFO)
logger = logging.getLogger(__name__)

class UserService(user_service_pb2_grpc.UserServiceServicer):
    def __init__(self):
        self.users = {}
        self.user_id_counter = 1
        
        # 初始化一些测试数据
        self.users["user-1"] = user_service_pb2.User(
            id="user-1",
            name="Charlie",
            email="charlie@python.com",
            age=35
        )
        self.users["user-2"] = user_service_pb2.User(
            id="user-2",
            name="Diana",
            email="diana@python.com",
            age=28
        )

    def GetUser(self, request, context):
        user_id = request.id
        logger.info(f"Getting user with ID: {user_id}")
        
        if user_id in self.users:
            return user_service_pb2.GetUserResponse(user=self.users[user_id])
        else:
            context.set_code(grpc.StatusCode.NOT_FOUND)
            context.set_details("User not found")
            return user_service_pb2.GetUserResponse()

    def CreateUser(self, request, context):
        user_id = f"user-{self.user_id_counter}"
        self.user_id_counter += 1
        
        user = user_service_pb2.User(
            id=user_id,
            name=request.name,
            email=request.email,
            age=request.age
        )
        
        self.users[user_id] = user
        logger.info(f"Created user: {user}")
        
        return user_service_pb2.CreateUserResponse(user=user)

    def ListUsers(self, request, context):
        limit = request.limit if request.limit > 0 else len(self.users)
        users_list = list(self.users.values())[:limit]
        
        logger.info(f"Listing {len(users_list)} users")
        return user_service_pb2.ListUsersResponse(users=users_list)

class HelloService(user_service_pb2_grpc.HelloServiceServicer):
    def SayHello(self, request, context):
        name = request.name
        message = f"Hello {name}! This is Python server"
        logger.info(f"Received hello request from: {name}")
        return user_service_pb2.HelloResponse(message=message)

    def SayHelloStream(self, request, context):
        name = request.name
        logger.info(f"Starting hello stream for: {name}")
        
        for i in range(5):
            message = f"Hello {name}! Message {i+1} from Python server"
            yield user_service_pb2.HelloResponse(message=message)
            time.sleep(1)  # 模拟一些处理时间

def serve():
    server = grpc.server(futures.ThreadPoolExecutor(max_workers=10))
    
    user_service_pb2_grpc.add_UserServiceServicer_to_server(UserService(), server)
    user_service_pb2_grpc.add_HelloServiceServicer_to_server(HelloService(), server)
    
    server.add_insecure_port('[::]:50052')
    server.start()
    
    logger.info("Python gRPC server starting on port 50052...")
    logger.info("Services available:")
    logger.info("- UserService (GetUser, CreateUser, ListUsers)")
    logger.info("- HelloService (SayHello, SayHelloStream)")
    
    try:
        server.wait_for_termination()
    except KeyboardInterrupt:
        server.stop(0)

if __name__ == '__main__':
    serve()