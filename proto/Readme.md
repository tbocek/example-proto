# Protocol Buffers Schema Evolution Demo

Application Architecture lecture demonstration showing Protocol Buffers schema evolution in Go.

## Contents

Console application demonstrating forward and backward compatibility:

* protobuf.go: Shows V1/V2 schema compatibility with serialization
* schema_v1.proto: Original schema (message, code)
* schema_v2.proto: Extended schema (adds timestamp field)
* build.sh: Generates Go code from proto definitions
* go.mod: Dependencies (google.golang.org/protobuf)

## Requirements

Go 1.25+
protoc compiler

## Running

```bash
./build.sh
go run protobuf.go
```

The example demonstrates Protocol Buffers' schema evolution using field numbers: V1 schema has fields 1-2, V2 adds field 3 (timestamp). Forward compatibility allows V2 readers to use Proto3's zero value (0) for missing fields. Backward compatibility allows V1 readers to ignore unknown field 3. Unlike Avro's schema-in-data approach, Protobuf relies on field numbers and zero values for versioning.