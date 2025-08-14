package main

import (
	"fmt"
	"time"
)

type emptyStruct struct{}

func doSomeWork(stop <-chan struct{}) {
	for {
		select {
		case <-stop:
			fmt.Println("stopping the channel")
			return
		default:
			fmt.Println("working is in progress")
			time.Sleep(500 * time.Millisecond)
		}
	}

}

func main() {
	ch := make(chan struct{})
	go doSomeWork(ch)
	time.Sleep(10 * time.Second)
	close(ch)
	time.Sleep(4 * time.Second)

}

