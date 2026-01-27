package main

import (
	"fmt"
	"math/rand"
	"sync"
	"time"
)

func Channel() {
	fmt.Println("-------------------------------")
	fmt.Println("Channel")
	orderChan := make(chan *Order)
	processedChan := make(chan *Order)
	wg := sync.WaitGroup{}
	wg.Add(2)
	go func() {
		defer wg.Done()
		for _, order := range generateOrders(20) {
			orderChan <- order
		}
		defer close(orderChan)
	}()
	go func() {
		defer wg.Done()
		for {
			select {
			case processedOrder, ok := <-processedChan:
				if !ok {
					fmt.Println("Processing channel closed")
					return
				}
				fmt.Printf("Processed Order %d with status %s\n", processedOrder.ID, processedOrder.Status)
			case <-time.After(1 * time.Second):
				fmt.Println("Timeout waiting for operations")
			}
		}
	}()
	go processOrdersChannel(orderChan, processedChan, &wg)
	wg.Wait()
}
func processOrdersChannel(
	inChan <-chan *Order,
	outChane chan<- *Order,
	wg *sync.WaitGroup) {
	defer wg.Done()
	for order := range inChan {
		time.Sleep(
			time.Duration(rand.Intn(500) *
				int(time.Millisecond)))
		order.Status = "Processed via Channel"
		outChane <- order
		fmt.Printf("Channel Processing order %d \n", order.ID)
	}
	defer close(outChane)
}
