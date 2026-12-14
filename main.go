
package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"strings"
	"sync"
	"time" // PHASE 8
)

type Job struct {
	ID     int    `json:"id"`
	Name   string `json:"name"`
	Status string `json:"status"`
}

type CreateJobRequest struct {
	Name string `json:"name"`
}

// Global variables
var jobs = []Job{}
var nextID = 1
var mu sync.Mutex

// PHASE 8: Buffered channel
var jobQueue = make(chan int, 100)

func homeHandler(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintln(w, "Welcome to GoQueue!")
}

func healthHandler(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintln(w, "Server is healthy")
}

func jobsHandler(w http.ResponseWriter, r *http.Request) {

	switch r.Method {

	case http.MethodGet:

		mu.Lock()

		result := make([]Job, len(jobs))
		copy(result, jobs)

		mu.Unlock()

		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(result)

	case http.MethodPost:

		var req CreateJobRequest

		err := json.NewDecoder(r.Body).Decode(&req)

		if err != nil {
			http.Error(w, "Invalid JSON", http.StatusBadRequest)
			return
		}

		if strings.TrimSpace(req.Name) == "" {
			http.Error(w, "Job name is required", http.StatusBadRequest)
			return
		}

		mu.Lock()

		job := Job{
			ID:     nextID,
			Name:   req.Name,
			Status: "pending",
		}

		jobs = append(jobs, job)
		nextID++

		mu.Unlock()

		
		jobQueue <- job.ID

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusCreated)

		json.NewEncoder(w).Encode(job)

	default:

		w.Header().Set("Allow", "GET, POST")
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
	}
}


func updateJobStatus(jobID int, status string) {

	mu.Lock()
	defer mu.Unlock()

	for i := range jobs {

		if jobs[i].ID == jobID {

			jobs[i].Status = status
			return
		}
	}
}


func worker(workerID int) {

	for jobID := range jobQueue {

		fmt.Printf("Worker %d picked up job %d\n",
			workerID, jobID)

		updateJobStatus(jobID, "processing")

		time.Sleep(5 * time.Second)

		updateJobStatus(jobID, "completed")

		fmt.Printf("Worker %d completed job %d\n",
			workerID, jobID)
	}
}

func main() {

	
	for i := 1; i <= 3; i++ {
		go worker(i)
	}

	http.HandleFunc("/", homeHandler)
	http.HandleFunc("/health", healthHandler)
	http.HandleFunc("/jobs", jobsHandler)

	fmt.Println("Server is running on port 8000")

	log.Fatal(http.ListenAndServe(":8000", nil))
}
