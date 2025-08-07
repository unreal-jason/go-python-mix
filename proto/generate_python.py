import os
import sys
import grpc_tools.protoc as protoc

def generate_python_protos():
    """生成Python的proto文件"""
    proto_file = "user_service.proto"
    output_dir = ".."
    
    # 确保输出目录存在
    os.makedirs(os.path.join(output_dir, "proto"), exist_ok=True)
    
    # 生成Python文件
    protoc.main([
        'grpc_tools.protoc',
        '--proto_path=.',  # 当前目录作为proto路径
        f'--python_out={output_dir}',
        f'--grpc_python_out={output_dir}',
        proto_file
    ])
    
    print("Python proto files generated successfully!")

if __name__ == "__main__":
    generate_python_protos()