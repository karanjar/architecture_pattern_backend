package singletone

import (
	"fmt"
	"sync"
)

type Sinletone struct {
	value int
}

var instance *Sinletone
var once sync.Once

func GetInstance() *Sinletone {
	once.Do(func() {
		instance = &Sinletone{value: 50}
	})
	return instance
}
func Singletonepattern() {
	//acess sinletone instance
	s1 := GetInstance()
	fmt.Println("singletone instance s1", s1.value)

	//access the singletone again

	s2 := GetInstance()
	fmt.Println("singletone instance s2", s2.value)

	//check if both sinletone are the same

	if s1 == s2 {
		fmt.Println("singletone pattern in the same instance")
	}
}
