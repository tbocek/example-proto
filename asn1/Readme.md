# ASN.1 Encoding Demo

Application Architecture lecture demonstration showing ASN.1 DER encoding in Rust.

## Contents

Single console application demonstrating ASN.1 serialization:

* main.rs: Encodes and decodes a struct using DER format
* Cargo.toml: Dependencies (rasn)

## Requirements

Rust 1.70+

## Running

```bash
cargo run
```

The example demonstrates ASN.1 DER encoding: a struct with an integer (77) and string ("Anybody there?") is serialized to binary format and then deserialized back. Unlike the C# UDP example's endianness issues, ASN.1 DER provides a standardized encoding that handles byte order automatically.