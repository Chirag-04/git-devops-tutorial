package main

import (
	"errors"
	"fmt"
	"time"
)

type order struct {
	id        string
	amount    float32
	status    string
	createdAt time.Time
}

func (o *order) update_status(status string) {
	o.status = status
}

func NewOrder(id string, amount float32) (*order, error) {
	if id == "" {
		return nil, errors.New("order id can not be empty")
	}
	if amount <= 0 {
		return nil, errors.New("order amount can not be less than 0")
	}
	o := order{
		id:        id,
		amount:    amount,
		status:    "pending",
		createdAt: time.Now(),
	}
	return &o, nil
}

func main() {
	firstOrder := order{
		id:        "999",
		amount:    345.61,
		status:    "pending",
		createdAt: time.Now(),
	}
	fmt.Println("First order details before", firstOrder)
	firstOrder.update_status("completed")
	fmt.Println("First order details after", firstOrder)
	myOrder, _ := NewOrder("123", 24.4252)
	fmt.Println("id of the order is ", myOrder.id)

	language := struct {
		name   string
		isGood bool
	}{"golang", true}
	fmt.Println(language)
}
