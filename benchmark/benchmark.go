package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"net/http"
	"sync"
	"time"
)

type Event struct {
	ID int `json:"id"`
	Data string `json:"data"`
}

func main(){
	mode := flag.String("mode","single","mode: (single or concurrent)")
	pollingType := flag.String("type","long","polling type: (short or long)")
	clients := flag.Int("clients",100,"No. of clients")
	flag.Parse()

	time.Sleep(6*time.Second) // giving some time to set up the database

	if *mode == "single" {
		benchmarkShortPolling()
		benchmarkLongPolling()

	} else if *mode == "concurrent" {
		benchmarkConcurrent(*pollingType,*clients)
	} else {
		fmt.Println("Invalid mode specified")
	}
	

}

func getShortPollingID() int{
	url := "http://localhost:8080/short"
	resp,err := http.Get(url)

	if err != nil{
		return -1
	}
	defer resp.Body.Close()

	var event Event
	json.NewDecoder(resp.Body).Decode(&event)

	return event.ID

}

func syncWithServer() int {
	syncID := getShortPollingID()
	for {
		newID := getShortPollingID()
		if newID > syncID {
			return newID
		}
		time.Sleep(100 * time.Millisecond)
	}
}

func benchmarkShortPolling(){
	fmt.Println("Synchronizing short poll baseline...")
	initialID := syncWithServer()
	start := time.Now()
	reqCount := 0

	for {
		reqCount++		
		currentID := getShortPollingID()
		if(currentID!=initialID){
			break
		}
		time.Sleep(500*time.Millisecond)

	}
	timeDuration := time.Since(start)
	fmt.Printf("No. of requests sent by client when using short polling (in single client mode) is : %d, and the time elapsed is : %s\n",reqCount,timeDuration)
}

func benchmarkLongPolling(){
	fmt.Println("Synchronizing long poll baseline...")
	initialID := syncWithServer()
	start := time.Now()
	url := fmt.Sprintf("http://localhost:8080/long?last_id=%d",initialID)
	resp,err := http.Get(url)
	if err == nil {
		resp.Body.Close()
	}
	timeDuration := time.Since(start)
	fmt.Printf("No. of requests sent by client when using long polling (in single client mode) is : 1, and the time elapsed is : %s\n",timeDuration)

}

func benchmarkConcurrent(pollingType string,clients int){
	fmt.Println("Synchronizing with server ticker...")
	syncID := getShortPollingID()
	for {
		if getShortPollingID() > syncID {
			break
		}
		time.Sleep(100 * time.Millisecond)
	}

	fmt.Println("Synchronized. Launching clients...")
	start := time.Now()
	var Wg sync.WaitGroup
	initialID := getShortPollingID()
	
	
	if pollingType == "short" {
		for i := 0;i<clients;i++ {
			Wg.Add(1)
			go func(){
				defer Wg.Done()
				benchmarkShortConcurrent(initialID)
			}()
		}		
	} else if pollingType == "long" {
		for i := 0;i<clients;i++ {
			Wg.Add(1)
			go func(){
				defer Wg.Done()
				benchmarkLongConcurrent(initialID)
			}()
		}
	} else {
		fmt.Println("Invalid polling type entered")
	}
	Wg.Wait()
	timeDuration := time.Since(start)

	fmt.Printf("Time elapsed when using %s (in concurrent mode) with %d clients is: %s\n",pollingType,clients,timeDuration)




}

func benchmarkShortConcurrent(initialID int){
	
	for {
		currentID := getShortPollingID()
		if currentID != initialID {
			return
		}
		time.Sleep(500*time.Millisecond)
	}
}

func benchmarkLongConcurrent(initialID int){
	url := fmt.Sprintf("http://localhost:8080/long?last_id=%d",initialID)
	resp,err := http.Get(url)
	if err == nil {
		resp.Body.Close()
	}
}

