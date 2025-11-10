package observer

import (
	"fmt"
	"time"
)

type Observer struct {
	name         string
	notification chan string
}
type Subject interface {
	Register(observer Observer)
	Notifyall(msg string)
}

type Newsagent struct {
	observers []*Observer
}

func (n *Newsagent) Register(observer Observer) {
	n.observers = append(n.observers, &observer)
}
func (n *Newsagent) Notifyall(msg string) {
	for _, o := range n.observers {
		m := fmt.Sprintf("message [%v] sent to observer named: %v ", msg, o.name)
		o.notification <- m
	}
}
func Observerpattern() {
	sub := &Newsagent{
		observers: []*Observer{},
	}

	o1 := Observer{
		name:         "time of india",
		notification: make(chan string),
	}
	o2 := Observer{
		name:         "decan Harald",
		notification: make(chan string),
	}
	sub.Register(o1)
	sub.Register(o2)

	go sub.Notifyall("Breaking News")

	for {
		select {
		case msg := <-o1.notification:
			fmt.Println("Message received on observer1", msg)
		case msg := <-o2.notification:
			fmt.Println("Message received on observer2", msg)
		case <-time.After(2 * time.Second):
			fmt.Println("No massage received on observer in 2 seconds ")
		}
	}

}
