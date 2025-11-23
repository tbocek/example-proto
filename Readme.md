# Protocol / RPC Examples

Code for Application Architecture course, showing various serialization and communication protocols.

## Project Structure

### Serialization Examples

**ASN.1 (Rust)** - Binary encoding with standardized DER format
- Demonstrates fixed-structure serialization
- Handles endianness automatically
- No schema evolution support

**Avro (Go)** - Schema-based serialization with evolution
- V1/V2 compatibility through default values
- Schema embedded in data or registry-based
- Forward and backward compatible

**Protocol Buffers (Go)** - Binary serialization with field numbers
- Field numbering enables schema evolution
- Zero values for missing fields (Proto3)
- Compact binary format

### RPC Communication Examples

**gRPC (Go)** - Modern RPC over HTTP/2
- Protocol Buffers for serialization
- Bidirectional streaming support
- Service contracts via proto files

**Thrift (Go)** - Cross-language RPC framework
- Binary protocol with buffered transport
- Field numbering like Protocol Buffers
- Multiple protocol/transport options

### Raw Socket Examples

**UDP/TCP (C#)** - Low-level socket programming
- Demonstrates endianness issues (UDP)
- Length-prefixed messages (TCP)
- Manual serialization challenges

## Common Patterns

All examples use the same basic message structure:
- `code`: Integer identifier
- `message`: String content
- `timestamp`: Added in V2 schemas (evolution demos)

Port 7000 used consistently across RPC examples.

## Requirements by Language

- **Rust**: 1.70+
- **Go**: 1.25+
- **.NET**: 9.0 SDK
- **Compilers**: protoc, thrift compiler (for respective examples)

## Key Comparisons

**Schema Evolution**: Avro (defaults) vs Protobuf/Thrift (field numbers) vs ASN.1 (none)

**Transport**: gRPC (HTTP/2) vs Thrift (binary TCP) vs raw sockets

**Encoding Overhead**: Binary formats < JSON/XML (not shown)

**Type Safety**: IDL-based (proto/thrift) vs runtime (Avro) vs manual (sockets)