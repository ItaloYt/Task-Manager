package main

import (
	"encoding/json"
	"fmt"
	"mime"
	"net/http"
	"os"
	"os/signal"
	"syscall"
)

func main() {
	// Tries to load the tasks from the cache file
	if data, err := os.ReadFile("tasks.json"); err != nil {
		fmt.Printf("ERROR: Failed to read tasks.json: %v\n", err)
	} else if err := json.Unmarshal(data, &tasks); err != nil {
		fmt.Printf("ERROR: Failed to unmarshal tasks: %v\n", err)
	}

	// Sets the mime types and creates the server.
	mime.AddExtensionType(".html", "text/html")
	mime.AddExtensionType(".css", "text/css")
	mime.AddExtensionType(".js", "text/javascript")
	
	mux := http.NewServeMux()

	mux.Handle("/", http.FileServer(http.Dir("frontend/")))
	mux.HandleFunc("/tasks", taskFile)
	mux.HandleFunc("/tasks/", taskDir)

	server := http.Server {
		Addr: ":8080",
		Handler: mux,
	}

	// Runs the server in another goroutine
	go func() {
		switch err := server.ListenAndServe(); err {
		case http.ErrServerClosed:
			return

		default:
			panic(fmt.Sprintf("FATAL: failed to listen to port :8080 - %v", err))
		}
	}()

	fmt.Printf("INFO: Starting server at http://localhost:8080\n")

	// Handles the interrupt and terminate signals
	stop := make(chan os.Signal, 1)
	signal.Notify(stop, syscall.SIGINT, syscall.SIGTERM)

	_ = <-stop

	if err := server.Close(); err != nil {
		fmt.Printf("ERROR: Failed to shutdown: %v\n", err)
	}

	// Tries to save the tasks to the cache file
	if data, err := json.Marshal(tasks); err != nil {
		fmt.Printf("ERROR: Failed to marshal tasks: %v\n", err)
	} else if err := os.WriteFile("tasks.json", data, 0644); err != nil {
		fmt.Printf("ERROR: Failed to write tasks.json: %v\n", err)
	}
}
