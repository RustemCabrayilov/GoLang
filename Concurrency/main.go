package main

import (
	"fmt"
	"math/rand"
	"sync"
	"time"
)

type Order struct {
	ID     int
	Status string
	mu sync.Mutex
}

var (
	totalUpdates int
	updateMutex  sync.Mutex
)

func main() {
	wg := sync.WaitGroup{}
	 wg.Add(4)
	orders := generateOrders(20)
	go func() {
		defer wg.Done()
		processOrders(orders)
	}()
	for i := 0; i < 3; i++ {
		go func() {
			defer wg.Done()
			for _, order := range orders {
				updateOrders(order)
			}
		}()
	}
	Channel()
	wg.Wait()
	reportOrders(orders)
	fmt.Println("All operations completed.")
	fmt.Println(totalUpdates)
}
func updateOrders(order *Order) {
	order.mu.Lock()
	time.Sleep(
		time.Duration(rand.Intn(500) *
			int(time.Millisecond)))
	status := []string{"Processing", "Shipped", "Delivered"}[rand.Intn(3)]
	order.Status = status
	order.mu.Unlock()
	fmt.Printf("Updated order %d to status %s\n", order.ID, order.Status)
	updateMutex.Lock()
	currentUpdates := totalUpdates
	time.Sleep(5 * time.Millisecond)
	totalUpdates = currentUpdates + 1
	defer updateMutex.Unlock()

}

func reportOrders(orders []*Order) {
	for i := 0; i < 5; i++ {
		time.Sleep(1 * time.Second)
		for _, order := range orders {
			fmt.Printf("Order %d is currently %s\n", order.ID, order.Status)
		}
		fmt.Println("----------------------------")
	}
}
func processOrders(orders []*Order) {
	for _, order := range orders {
		time.Sleep(
			time.Duration(rand.Intn(500) *
				int(time.Millisecond)))

		fmt.Printf("Processing order %d\n", order.ID)
	}
}

func generateOrders(count int) []*Order {
	orders := make([]*Order, count)
	for i := 0; i < count; i++ {
		orders[i] = &Order{ID: i + 1, Status: "Pending"}
	}
	return orders
}
