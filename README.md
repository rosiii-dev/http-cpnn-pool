# **HTTP Connection Pool (Go)**

A lightweight and educational **HTTP connection pool implementation in Go**.  
This project demonstrates how to build a reusable pool of HTTP clients and how multiple goroutines can share a limited number of connections efficiently.

This example is ideal for developers who want to learn:

- How connection pools work internally
- Concurrency patterns in Go
- Resource sharing using channels
- HTTP keep‑alive behavior
- Worker coordination

No database and no external services are required — a mock HTTP server is included.

---

## **Features**

- Simple and clean HTTP connection pool implementation
- Pool created with a fixed number of reusable HTTP clients
- Workers borrow and return clients efficiently
- Mock HTTP server included
- Demonstrates how goroutines wait when the pool is exhausted
- Shutdown‑safe implementation
- 100% pure Go (no external dependencies)

---

## **Project Structure**

```
http-conn-pool/
│
├── go.mod
├── main.go
│
└── pool/
    └── pool.go
```

### **main.go**

Contains the mock HTTP server and a demo with multiple workers borrowing connections from a pool.

### **pool/pool.go**

Contains the implementation of the HTTP connection pool.

---

## **How It Works**

1. At startup, the pool creates **N reusable HTTP clients**.
2. The clients are placed in a buffered channel — this is the pool.
3. Each worker goroutine:
   - Borrows a client (`Borrow()`)
   - Sends an HTTP GET request
   - Returns the client (`Return()`)
4. If all clients are in use, a worker will block until one becomes available.
5. The mock server helps visualize concurrent HTTP requests.

---

## **Usage**

Clone the project:

```
git clone https://github.com/rosiii-dev/http-conn-pool
cd http-conn-pool
```

Install dependencies:

```
go mod tidy
```

Run the app:

```
go run main.go
```

You will see output like:

```
Mock server listening on :8080
Starting 10 workers using only 3 HTTP connections...
[Worker 7] Got response with status: 200 OK
[Worker 2] Got response with status: 200 OK
[Worker 9] Got response with status: 200 OK
...
```

This shows workers reusing the same clients — the pool is working.

---

## **Configuration**

The pool can be configured in:

```
pool.NewPool(size int, timeout time.Duration)
```

### **size**

Number of reusable HTTP connections (clients) created at startup.

### **timeout**

Idle connection timeout for the underlying HTTP transport.

---

## **Why Go?**

This project is written in Go because the language is naturally suited for:

- High‑performance networking
- Lightweight concurrency (goroutines)
- Channel‑based resource sharing
- Clean pool design patterns

This results in a cleaner and more understandable connection pool implementation than Python or JavaScript.

---

## **Example Code Snippets**

### **Create a pool**

```
p := pool.NewPool(3, 10*time.Second)
defer p.Close()
```

### **Borrow and return a client**

```
item, _ := p.Borrow()
resp, _ := item.Client.Get("http://localhost:8080/hello")
p.Return(item)
```

---

## **Future Improvements**

If you want to extend this project, here are recommended next steps:

- Add borrow timeouts (e.g., fail if no connection after X ms)
- Add health checks (detect dead connections)
- Add metrics: wait time, hit rate, usage count
- Convert it into a **generic** resource pool
- Implement a Kafka producer connection pool using the same logic

If you want any of those features, I can write them for you.

---

## **License**

MIT — free to use and modify.
