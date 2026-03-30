package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	_ "net/http/pprof"
	"strconv"
	"sync"
	"time"
)


type Event struct {
	ID int `json:"id"`
	Data string `json:"data"`
}

var (
	currentEvent Event
	mu sync.RWMutex
	subscribers []chan Event // a slice of channels of type events, holding all the long polling clients waiting for a new event to happen
)

func main(){
	go generateEvents()
	http.HandleFunc("/short",shortPolling)
	http.HandleFunc("/long",longPolling)
	http.ListenAndServe(":8080",nil) // a blocking call, the server runs indefinitely until manually stopped (using Ctrl + C)
}


//Background worker simulating infrequent updates
func generateEvents(){
	counter := 0
	for {
		time.Sleep(5*time.Second) // We are updating the data every 5 seconds
		counter++
		event := Event{
			ID :counter,
			Data: fmt.Sprintf("Event Data : %d", counter),

		}

		mu.Lock()
		currentEvent = event

		// notify all the long polling clients waiting for new event
		for _,ch := range subscribers{
			select{ // using select statement instead of directly using ch<-currentEvent because we don't want to block the function in case the channel is full
			case ch<-currentEvent:
			default:
			}
			
		}
		subscribers = nil
		mu.Unlock()
	}
}

// returns the result immediately
func shortPolling (w http.ResponseWriter, r *http.Request){
	var event Event
	mu.RLock()
	event = currentEvent
	mu.RUnlock()

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(event)

}

// waits and returns the result after some new event occurs or timeout happens
func longPolling (w http.ResponseWriter, r *http.Request){
	lastIDStr := r.URL.Query().Get("last_id")
	lastID,_ := strconv.Atoi(lastIDStr)
	mu.RLock()
	if currentEvent.ID>lastID {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(currentEvent)
		return
	}
	mu.RUnlock()

	ch := make(chan Event, 1) // Each client is waiting for only 1 event to happen at a time
	mu.Lock()
	subscribers = append(subscribers,ch)
	mu.Unlock()

	select{
	case event:= <-ch:
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(event)
	case <-time.After(15*time.Second):
		w.WriteHeader(http.StatusNotModified)
	case <-r.Context().Done():
		return
	}



}
