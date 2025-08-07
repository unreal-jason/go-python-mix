@echo off
protoc --go_out=.. --go-grpc_out=.. --go_opt=paths=source_relative --go-grpc_opt=paths=source_relative user_service.proto
echo Go proto files generated successfully!
pause