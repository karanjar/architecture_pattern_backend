package decorator

import "fmt"

type Decorator interface {
	Getprice() int
	Getingredient() string
}

type Coffee struct {
	price          int
	baseingredient string
}

func (c *Coffee) Getprice() int {
	return c.price
}
func (c *Coffee) Getingredient() string {
	return c.baseingredient
}

type Milk struct {
	basedecorator Decorator
}

func (m *Milk) Getprice() int {
	return m.basedecorator.Getprice() + 10
}
func (m *Milk) Getingredient() string {
	return fmt.Sprintf("Milk is added on top of the [%v]", m.basedecorator.Getingredient())
}

type Sugar struct {
	basedecorator Decorator
}

func (s *Sugar) Getprice() int {
	return s.basedecorator.Getprice() + 4
}

func (s *Sugar) Getingredient() string {
	return fmt.Sprintf("sugar is added on top of the [%v]", s.basedecorator.Getingredient())
}

func Decoratorpattern() {
	coffee := &Coffee{
		price:          20,
		baseingredient: "Black coffee",
	}
	milk := &Milk{coffee}
	fmt.Println(milk.Getprice())
	fmt.Println(milk.Getingredient())

	sugar := &Sugar{milk}
	fmt.Println(sugar.Getprice())
	fmt.Println(sugar.Getingredient())
}
