# Avro Schema Evolution Demo

Application Architecture lecture demonstration showing Avro schema evolution in Go.

## Contents

Single console application demonstrating forward and backward compatibility:

* avro.go: Shows V1/V2 schema compatibility with serialization
* go.mod: Dependencies (hamba/avro)

## Requirements

Go 1.25+

## Running

```bash
go run avro.go
```

The example demonstrates Avro's schema evolution capabilities: a V1 schema with message and code fields is extended to V2 with an added timestamp field (default: 0). Forward compatibility allows V2 readers to process V1 data by applying the default. Backward compatibility allows V1 readers to ignore unknown V2 fields. Unlike ASN.1's fixed structure or manual serialization's brittleness, Avro handles versioning through explicit schemas.