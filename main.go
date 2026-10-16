package main

import (
	"fmt"
	"net/http"
	"os"
	"time"

	"rate-limiter/limiter"
)

func main() {
	// REDIS_URL switches on distributed mode, e.g. rediss://default:<password>@<host>.upstash.io:6379
	// Without it, the server falls back to the in-memory limiter.
	var rl limiter.Limiter
	if url := os.Getenv("REDIS_URL"); url != "" {
		rl = limiter.NewRedisLimiter(url, 5, 10*time.Second)
		fmt.Println("Using Redis rate limiter")
	} else {
		ml := limiter.NewMultiLimiter(5, 10*time.Second)
		ml.StartCleanup(1*time.Minute, 5*time.Minute)
		defer ml.Stop()
		rl = ml
		fmt.Println("REDIS_URL not set, using in-memory rate limiter")
	}

	helloHandler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintln(w, "hello! request allowed.")
	})

	// Middleware takes any Limiter, so RedisLimiter and MultiLimiter both work
	http.Handle("/", limiter.Middleware(rl, helloHandler))

	fmt.Println("Server running on http://localhost:8080")
	http.ListenAndServe(":8080", nil)
}
