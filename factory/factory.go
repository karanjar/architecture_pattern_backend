package factory

import "fmt"

type Paymentmethod interface {
	pay(amount int) string
}

type Credit struct{}
type Debit struct{}
type Upi struct{}

func (c *Credit) pay(amount int) string {
	return fmt.Sprintf("Amount: %v is paid using credit card", amount)
}
func (d *Debit) pay(amount int) string {
	return fmt.Sprintf("Amount: %v is paid using debit card", amount)
}
func (u *Upi) pay(amount int) string {
	return fmt.Sprintf("Amount: %v is paid using upi", amount)
}

func Paymentfactory(method string) (Paymentmethod, error) {
	switch method {
	case "credit":
		return &Credit{}, nil
	case "debit":
		return &Debit{}, nil
	case "upi":
		return &Upi{}, nil
	default:
		return nil, fmt.Errorf("Unsupported method: %s", method)
	}
}
func Factorypattern() {
	m, _ := Paymentfactory("upi")
	fmt.Println(m.pay(200))

	m, _ = Paymentfactory("credit")
	fmt.Println(m.pay(200))

	m, _ = Paymentfactory("debit")
	fmt.Println(m.pay(200))

}
