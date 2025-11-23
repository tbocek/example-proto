# Network Communication Demo

Application Architecture lecture demonstration showing TCP and UDP socket programming in C#.

## Contents

Four separate console applications demonstrating client/server communication:

* TcpListener: TCP server listening on port 7000
* TcpSender: TCP client sending a message
* UdpListener: UDP server listening on port 7000  
* UdpSender: UDP client sending a uint32 value

## Requirements

.NET 9.0 SDK

## Running

Copy from `run.sh` to run projects:

```
dotnet run --project TcpListener
dotnet run --project TcpSender
```

## Implementation Notes

The UDP example demonstrates a common endianness issue: the sender uses little-endian encoding (BitConverter.GetBytes) while the receiver assumes big-endian byte order in manual decoding. This causes the value 77 (0x0000004D) to be decoded incorrectly as 1291845632 (0x4D000000).

The TCP example sends a length-prefixed message where the first byte indicates message length. This is our baseline of 15 bytes.