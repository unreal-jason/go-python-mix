#!/bin/bash
# Windows下使用PowerShell运行
# protoc --go_out=. --go-grpc_out=. user_service.proto

# Windows PowerShell命令
protoc --go_out=.. --go-grpc_out=.. --go_opt=paths=source_relative --go-grpc_opt=paths=source_relative user_service.proto