
package person

import "fmt"


type Person struct {
	Name string
	Age  int
}


func New(name string, age int) *Person {
	return &Person{
		Name: name,
		Age:  age,
	}
}


func (p *Person) Birthday() {
	p.Age++
}


func (p Person) String() string {
	return fmt.Sprintf("%s (%d)", p.Name, p.Age)
}
