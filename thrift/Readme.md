# Apache Thrift RPC Demo

Application Architecture lecture demonstration showing Apache Thrift RPC in Go.

## Contents

Client/server application demonstrating RPC communication:

* server.go: Thrift server listening on port 7000
* client.go: Thrift client making RPC calls
* schema.thrift: Service and struct definitions (V1 and V2)
* build.sh: Generates Go code from thrift definitions
* go.mod: Dependencies (apache/thrift)

## Requirements

Go 1.25+
Apache Thrift compiler

## Running

```bash
./build.sh
# Terminal 1:
go run server.go

# Terminal 2:
go run client.go
```

The example demonstrates Thrift's RPC communication with schema evolution: client sends AMessageV1 (message, code) to the SendMessage service, server responds with AMessageV2 (message, code, timestamp). Unlike gRPC which uses HTTP/2, Thrift uses binary protocol with buffered transport. Field numbering (1, 2, 3) enables forward/backward compatibility similar to Protocol Buffers.