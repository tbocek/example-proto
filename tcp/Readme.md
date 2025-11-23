# Network Communication Demo

Application Architecture lecture demonstration showing TCP socket programming in C#.

## Contents

Four separate console applications demonstrating client/server communication:

* TcpListener: TCP server listening on port 7000
* TcpSender: TCP client sending a message

## Requirements

.NET 9.0 SDK

## Running

Copy from `run.sh` to run projects:

```
dotnet run --project TcpListener
dotnet run --project TcpSender
```

The TCP example sends a length-prefixed message where the first byte indicates message length. This is our baseline of 15 bytes.