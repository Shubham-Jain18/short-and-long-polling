# Polling Architectures: Short vs. Long Polling

## Polling Protocol
Polling is a technique operating over the HTTP protocol where a client repeatedly requests data from a server to detect state changes. 

## Tradeoffs: Polling vs. Alternatives
Alternative protocols include WebSockets (TCP full-duplex) and Server-Sent Events (SSE unidirectional).

* **Use Polling:** Strict firewall restrictions block persistent connections. The application requires legacy environment support. Data updates are highly infrequent.
* **Use WebSockets/SSE:** Application requires real-time, low-latency, bidirectional data exchange. Infrastructure must support high concurrent connections without HTTP header overhead per message.

## Tradeoffs: Short vs. Long Polling
* **Short Polling:** 
  * **Pros:** Simple implementation. Predictable server resource consumption per request. Transient connections.
  * **Cons:** High network traffic overhead. CPU waste on server processing continuous requests for unchanged data. Artificial latency bound by the polling interval duration.
* **Long Polling:**
  * **Pros:** Near real-time data delivery. Lower network request volume.
  * **Cons:** High server RAM consumption tying up file descriptors and goroutines for prolonged open connections. Requires complex handling for timeouts and client disconnects.

## Codebase Overview
The codebase consists of a Go server and a concurrent benchmark client.
* **Server (`server.go`):** Mutates state every 5 seconds. Exposes `/short` which returns current state immediately and `/long` which holds the request open via a channel until the next state mutation.
* **Client (`benchmark.go`):** Synchronizes with the server ticker. Measures execution time and request volume for single clients or initiates a 1000-client concurrent load test.

## Execution and Benchmarking Commands

Start the server in a dedicated terminal:
```bash
go run server/server.go
```

Execute single client baseline metrics:
```bash
go run benchmark/benchmark.go -mode=single
```

Execute concurrent load tests:
```bash
go run benchmark/benchmark.go -mode=concurrent -type=short -clients=1000
```

```bash
go run benchmark/benchmark.go -mode=concurrent -type=long -clients=1000
```

Capture CPU and Memory (Heap) profiles during concurrent load execution:
```bash
go run benchmark/benchmark.go -mode=concurrent -type=short -clients=1000 & sleep 6 && go tool pprof -top http://localhost:8080/debug/pprof/profile?seconds=5
```

```bash
go run benchmark/benchmark.go -mode=concurrent -type=long -clients=1000 & sleep 6 && go tool pprof -top http://localhost:8080/debug/pprof/heap
```

## Benchmark Results and Analysis

### Single Client Execution
* **Short Polling:** 11 requests, 5.016s elapsed.
* **Long Polling:** 1 request, 4.981s elapsed.

**Analysis:** Short polling incurs a latency penalty (34ms) caused by interval misalignment. It generates 10 wasted network requests and server processing cycles to acquire the identical state change long polling achieves with 1 sustained request.

### Concurrent Load (1000 Clients)
* **Short Polling:** 5.263s elapsed.
* **Long Polling:** 4.935s elapsed.

### Hardware Metrics Analysis (pprof)

**CPU Profile**
* **Short Polling:** ~1.94s active CPU time during a 5-second window. The CPU is saturated with kernel-level network I/O (`syscall.Syscall6`) and Go scheduler context switching to manage thousands of transient HTTP connections.
* **Long Polling:** ~0.13s active CPU time. Near-zero overhead. The connections park in the `select` block, utilizing no CPU cycles while waiting for the broadcast channel.

**Memory (Heap) Profile**
* **Short Polling:** ~1.5 MB total heap usage. Connections close immediately after responding, freeing memory. Memory churn exists but baseline retention is minimal.
* **Long Polling:** ~6.3 MB total heap usage. Maintaining 1000 suspended HTTP connections requires holding open TCP sockets, read/write buffers (`bufio`), and active goroutine stacks (`runtime.malg`) continuously in RAM.

**Conclusion:** Short polling trades CPU cycle efficiency and network bandwidth for a low memory footprint. Long polling trades server RAM capacity for high CPU efficiency and real-time latency reduction.