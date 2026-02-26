package main

import (
	"fmt"
	"net/http"
	"rate-limiter/limiter"
)

var bucket = limiter.NewTokenBucket(5, 1)

func allowHandler(w http.ResponseWriter, r *http.Request) {
	if bucket.Allow() {
		fmt.Fprintf(w, "Request Allowed")
	} else {
		http.Error(w, "Too Many Requests", http.StatusTooManyRequests)
	}
}

func main() {
	http.HandleFunc("/allow", allowHandler)
	http.ListenAndServe(":8080", nil)
}
