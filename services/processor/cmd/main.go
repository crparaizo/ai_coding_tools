package main

import (
	"log"
	"time"
)

func main() {
	log.Println("processor started")

	for {
		time.Sleep(5 * time.Second)
		log.Println("processor alive")
	}
}
