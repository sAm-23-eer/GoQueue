
package main

import (
    "fmt"
    "net/http"
    "log"
	"encoding/json"
)
type Job struct{
	ID int `json:"id"`
	Name string `json:"name"`
	Status string `json:"status"`
}
func homeHandler(w http.ResponseWriter, r *http.Request) {
    fmt.Fprintln(w, "Welcome to GoQueue!")
}

func healthHandler(w http.ResponseWriter, r *http.Request) {
    fmt.Fprintln(w, "Server is healthy")
}

func jobsHandler(w http.ResponseWriter, r *http.Request) {

    switch r.Method {

    case http.MethodGet:

        job := Job{
            ID:     1,
            Name:   "send_email",
            Status: "pending",
        }

        w.Header().Set("Content-Type", "application/json")

        json.NewEncoder(w).Encode(job)

    case http.MethodPost:
        fmt.Fprintln(w, "Creating a new job")

    default:
        http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
    }
}

func main() {
    http.HandleFunc("/", homeHandler)
    http.HandleFunc("/health", healthHandler)
    http.HandleFunc("/jobs", jobsHandler)

    fmt.Println("Server is running on port 8000")

    log.Fatal(http.ListenAndServe(":8000", nil))
}
