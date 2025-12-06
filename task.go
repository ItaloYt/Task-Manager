package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"strings"
)

type Task struct {
	Title string
	Description string
	ID uint
	Completed bool
}

type Tasks struct {
	Tasks map[uint]Task // Task by ID
	Ids map[string]uint // Task ID by Task Title
}

var tasks = Tasks{
	Tasks: make(map[uint]Task),
	Ids: make(map[string]uint),
}

// Task and Tasks Marshal and Unmarshal implementations
func (self *Task) UnmarshalJSON(data []byte) error {
	var mapped map[string]any
	if err := json.Unmarshal(data, &mapped); err != nil { return err }

	if title, ok := mapped["title"]; !ok { 
		return fmt.Errorf("Missing title field")
	} else { 
		self.Title = title.(string)
	}

	if desc, ok := mapped["description"]; !ok { 
		return fmt.Errorf("Missing description field")
	} else { 
		self.Description = desc.(string)
	}

	if id, ok := mapped["id"]; ok {
		self.ID = uint(id.(float64))
	}

	if completed, ok := mapped["completed"]; ok {
		self.Completed = completed.(bool)
	}

	return nil
}

func (self Task) MarshalJSON() ([]byte, error) {
	return fmt.Appendf([]byte{}, "{\"title\": \"%s\", \"description\": \"%s\", \"id\": %d, \"completed\": %t}", self.Title, self.Description, self.ID, self.Completed), nil
}

func (self *Tasks) UnmarshalJSON(data []byte) error {
	var tasks []Task
	if err := json.Unmarshal(data, &tasks); err != nil { return err }

	for _, task := range tasks {
		self.Tasks[task.ID] = task
		self.Ids[task.Title] = task.ID
	}

	return nil
}

func (self Tasks) MarshalJSON() ([]byte, error) {
	var tasks []Task

	for _, task := range self.Tasks {
		tasks = append(tasks, task)
	}

	if len(tasks) == 0 { return []byte("[]"), nil }

	return json.Marshal(tasks)
}

// Handles /tasks requests
func taskFile(res http.ResponseWriter, req *http.Request) {
	res.Header().Set("Access-Control-Allow-Origin", "*")
	res.Header().Set("Content-Type", "application/json")

	switch req.Method {
	// CORS preflight request
	case http.MethodOptions:
        res.Header().Set("Access-Control-Allow-Methods", "GET, POST")
        res.Header().Set("Access-Control-Allow-Headers", "Content-Type")
        res.WriteHeader(http.StatusOK)

	// Retrieves all tasks as a json
	case http.MethodGet:
		if data, err := json.Marshal(tasks); err != nil {
			res.WriteHeader(http.StatusInternalServerError)
			return
		} else { res.Write(data) }

	// Creates a new task
	case http.MethodPost:
		decoder := json.NewDecoder(req.Body)

		var task Task
		if err := decoder.Decode(&task); err != nil {
			res.WriteHeader(http.StatusInternalServerError)
			msg := fmt.Sprintf("ERROR: Failed to decode json: %v", err)
			res.Write([]byte(msg))

			fmt.Println(msg)
			return 
		}

		// Cancels if there's another task with the same name
		if _, ok := tasks.Ids[task.Title]; ok {
			res.WriteHeader(http.StatusConflict)
			res.Write([]byte("ERROR: Task already exists"))
			return
		}

		task.ID = uint(len(tasks.Tasks))
		task.Completed = false

		tasks.Tasks[task.ID] = task
		tasks.Ids[task.Title] = task.ID
		res.WriteHeader(http.StatusCreated)

	default:
		res.WriteHeader(http.StatusMethodNotAllowed)
		return
	}
}

// Handles /tasks/ requests
func taskDir(res http.ResponseWriter, req *http.Request) {
	res.Header().Set("Access-Control-Allow-Origin", "*")
	res.Header().Set("Content-Type", "application/json")

	switch req.Method {
	// CORS preflight request
	case http.MethodOptions:
		res.Header().Set("Access-Control-Allow-Methods", "GET, DELETE, PUT")
		res.Header().Set("Access-Control-Allow-Headers", "Content-Type")

		res.WriteHeader(http.StatusOK)

	// Updates a task
	case http.MethodPut:
		var id uint
		
		// Tries to get the id from the url
		if value, err := strconv.ParseUint(strings.TrimPrefix(req.URL.Path, "/tasks/"), 10, 64); err != nil {
			res.WriteHeader(http.StatusBadRequest)
			msg := fmt.Sprintf("ERROR: Failed to parse parameter: %v", err)
			res.Write([]byte(msg))
	
			return
		} else { id = uint(value) }

		decoder := json.NewDecoder(req.Body)

		task := tasks.Tasks[id]

		var newTask Task
		if err := decoder.Decode(&newTask); err != nil {
			res.WriteHeader(http.StatusInternalServerError)
			msg := fmt.Sprintf("ERROR: Failed to decode json: %v", err)
			res.Write([]byte(msg))

			fmt.Println(msg)
			return
		}

		// The AI Assistant made the client .js code to send all the task as json even though it us unnecessary, but since it did this anyway, let's check if it matches the server's task
		if newTask.ID != task.ID || newTask.Title != task.Title || newTask.Description != task.Description {
			res.WriteHeader(http.StatusBadRequest)
			res.Write([]byte("ERROR: Task didn't match"))

			return
		}

		// We would only need to update the Completed field, but since everything matches, we don't need to specify it
		tasks.Tasks[id] = newTask
		res.WriteHeader(http.StatusOK)

	// Deletes a task
	case http.MethodDelete:
		var id uint

		// Tries to get the task id from the url
		if value, err := strconv.ParseUint(strings.TrimPrefix(req.URL.Path, "/tasks/"), 10, 64); err != nil {
			res.WriteHeader(http.StatusBadRequest)
			msg := fmt.Sprintf("ERROR: Failed to parse parameter: %v", err)
			res.Write([]byte(msg))

			return
		} else { id = uint(value) }

		// Cancels if the task doesn't exists
		if _, ok := tasks.Tasks[id]; !ok {
			res.WriteHeader(http.StatusNotFound)
			return
		}

		delete(tasks.Ids, tasks.Tasks[id].Title)
		delete(tasks.Tasks, id)

		res.WriteHeader(http.StatusNoContent)

	default:
		res.WriteHeader(http.StatusMethodNotAllowed)
		return
	}
}
