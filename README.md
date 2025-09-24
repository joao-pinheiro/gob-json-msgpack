# Go Serialization Benchmark

A comprehensive benchmarking application comparing JSON, GOB, and MessagePack serialization performance in Go across different data structure sizes.

## Overview

This project benchmarks three popular serialization formats:
- **JSON**: Text-based, human-readable format with wide language support
- **GOB**: Go's native binary format optimized for Go-to-Go communication
- **MessagePack**: Binary format that's more compact than JSON with cross-language support

## Benchmark Details

The benchmark tests three struct sizes:
- **Small (256 bytes)**: Basic struct with common fields
- **Medium (1024 bytes)**: Struct with additional collections and metadata
- **Large (4096 bytes)**: Complex struct with extensive text fields and nested data

Each format is tested for:
- Encoding performance (serialization)
- Decoding performance (deserialization)
- Combined encode+decode performance
- Serialized data size

## Prerequisites

- Go 1.22.2 or later
- Dependencies (automatically installed):
  - `github.com/vmihailenco/msgpack/v5`
  - `github.com/google/flatbuffers`

## Installation and Usage

1. Clone or download the project
2. Install dependencies:
   ```bash
   go mod tidy
   ```
3. Run the benchmark:
   ```bash
   go run main.go
   ```

## Sample Output

```
JSON vs GOB Encoding/Decoding Benchmark
=======================================

256-byte struct benchmarks:
Encoding:
JSON 256B Encode - Size: 454 bytes, Time: 1.208s, Ops: 592996, ns/op: 2038
GOB 256B Encode - Size: 480 bytes, Time: 1.235s, Ops: 215790, ns/op: 5723
MsgPack 256B Encode - Size: 357 bytes, Time: 1.215s, Ops: 1000000, ns/op: 1215

Decoding:
JSON 256B Decode - Time: 1.170s, Ops: 208476, ns/op: 5612
GOB 256B Decode - Time: 1.120s, Ops: 49846, ns/op: 22477
MsgPack 256B Decode - Time: 1.050s, Ops: 624409, ns/op: 1682

Combined (encode + decode):
JSON 256B Combined - Size: 454 bytes, Time: 1.072s, Ops: 144362, ns/op: 7429
GOB 256B Combined - Size: 480 bytes, Time: 1.142s, Ops: 39228, ns/op: 29132
MsgPack 256B Combined - Size: 357 bytes, Time: 1.069s, Ops: 357638, ns/op: 2991
```

## Key Findings

### Performance Rankings (fastest to slowest):

**Encoding Performance:**
1. MessagePack (fastest)
2. JSON
3. GOB (slowest)

**Decoding Performance:**
1. MessagePack (fastest)
2. JSON
3. GOB (slowest)

**Size Efficiency:**
- Small/Medium data: MessagePack < JSON < GOB
- Large data: GOB < MessagePack < JSON

### When to Use Each Format:

**JSON**
- Human-readable format needed
- Web APIs and configuration files
- Maximum compatibility across languages
- Simple data structures

**GOB**
- Go-to-Go communication only
- Type safety is critical
- Handling complex Go-specific types (interfaces, pointers)
- Network protocols between Go services

**MessagePack**
- Best overall performance needed
- Cross-language compatibility required
- Network bandwidth is a concern
- Binary format acceptable

## Understanding the Metrics

- **ns/op**: Nanoseconds per operation (lower is better)
- **Ops**: Number of operations performed during benchmark
- **Size**: Serialized data size in bytes (lower is better for network/storage)
- **Time**: Total benchmark duration

## Project Structure

```
gob-vs-json/
├── main.go          # Main benchmark application
├── go.mod           # Go module definition
├── go.sum           # Dependency checksums
└── README.md        # This file
```

## Extending the Benchmark

To add new serialization formats:

1. Add the dependency to `go.mod`
2. Implement encoding/decoding functions
3. Create benchmark functions for all struct sizes
4. Update the main benchmark runner

