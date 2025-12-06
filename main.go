package main

import (
	"http-conn-poll/pool"
	"log"
	"math/rand"
	"net/http"
	"time"
)

func startMockServer() {
	http.HandleFunc("/hello", func(w http.ResponseWriter, r *http.Request) {
		time.Sleep(time.Duration(rand.Intn(200)) * time.Millisecond) // simulate work
		w.Write([]byte("Hello Rasoul!"))
	})

	go func() {
		log.Println("Mock server listening on :8080")
		http.ListenAndServe(":8080", nil)
	}()
}

func worker(id int, p *pool.Pool) {
	for {
		item, err := p.Borrow()
		if err != nil {
			log.Printf("[Worker %d] Pool closed", id)
			return
		}

		resp, err := item.Client.Get("http://localhost:8080/hello")
		if err != nil {
			log.Printf("[Worker %d] Request error: %v", id, err)
		} else {
			resp.Body.Close()
			log.Printf("[Worker %d] Got response with status: %s", id, resp.Status)
		}

		p.Return(item)
		time.Sleep(time.Duration(rand.Intn(500)) * time.Millisecond)
	}
}

func main() {
	rand.New(rand.NewSource(time.Now().UnixNano()))
	startMockServer()

	p := pool.NewPool(3, 10*time.Second)
	defer p.Close()

	log.Println("Starting 10 workers using only 3 HTTP connections...")

	for i := 1; i <= 10; i++ {
		go worker(i, p)
	}

	select {}
}
