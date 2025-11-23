# gRPC Communication Demo

Application Architecture lecture demonstration showing gRPC remote procedure calls in Go.

## Contents

Client/server application demonstrating RPC communication:

* server.go: gRPC server listening on port 7000
* client.go: gRPC client making RPC calls
* schema_grpc.proto: Service and message definitions
* build.sh: Generates Go code from proto definitions
* go.mod: Dependencies (google.golang.org/grpc)

## Requirements

Go 1.25+
protoc compiler with gRPC plugin

## Running

```bash
./build.sh
# Terminal 1:
go run server.go

# Terminal 2:
go run client.go
```

The example demonstrates gRPC's RPC communication: client sends AMessageV1 (code, message) to the SendMessage service method, server responds with BMessageV1 (timestamp). Unlike raw UDP/TCP or serialization examples, gRPC provides structured service contracts with automatic serialization, type safety, and HTTP/2 transport. The proto definition serves as both IDL and wire format specification.