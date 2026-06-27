package repo

import (
	"fmt"
	"myapp/internal/model"
	"time"
)

type UserService struct {
	delayMs int
}

func NewUserService(delayMs int) *UserService {
	return &UserService{
		delayMs: delayMs,
	}
}

func (us *UserService) Init(ch chan<- model.InitResult) {
	time.Sleep(time.Duration(us.delayMs) * time.Millisecond)
	fmt.Printf("[UserService] подключение...\n")
	ch <- model.InitResult{
		ServiceName: "UserService",
		Err:         nil,
	}
}

type OrderService struct {
	delayMs int
}

func NewOrderService(delayMs int) *OrderService {
	return &OrderService{
		delayMs: delayMs,
	}
}

func (o *OrderService) Init(ch chan<- model.InitResult) {
	time.Sleep(time.Duration(o.delayMs) * time.Millisecond)
	fmt.Printf("[OrderService] подключение...\n")
	ch <- model.InitResult{
		ServiceName: "OrderService",
		Err:         nil,
	}
}

type NotificationService struct {
	delayMs int
}

func NewNotificationService(delayMs int) *NotificationService {
	return &NotificationService{
		delayMs: delayMs,
	}
}

func (n *NotificationService) Init(ch chan<- model.InitResult) {
	time.Sleep(time.Duration(n.delayMs) * time.Millisecond)
	fmt.Printf("[NotificationService] подключение...\n")
	ch <- model.InitResult{
		ServiceName: "NotificationService",
		Err:         nil,
	}
}
