package chapter3

import (
	"fmt"
	"math"
)

type Shape interface {
	Area() float32
	Perimeter() float32
}

type Rectangle struct {
	Width  float32
	Height float32
}

func (r Rectangle) Area() float32 {
	ret := r.Width * r.Height
	fmt.Printf("矩形面积为：%v\n", ret)
	return ret
}

func (r Rectangle) Perimeter() float32 {
	ret := 2 * (r.Width + r.Height)
	fmt.Printf("矩形周长为：%v\n", ret)
	return ret
}

type Circle struct {
	Radius float32
}

func (c Circle) Area() float32 {
	ret := math.Pi * c.Radius * c.Radius
	fmt.Printf("圆形面积为：%v\n", ret)
	return ret
}

func (c Circle) Perimeter() float32 {
	ret := 2 * math.Pi * c.Radius
	fmt.Printf("圆形周长为：%v\n", ret)
	return ret
}

type Person struct {
	Name string
	Age  uint32
}

type Employee struct {
	EmployeeID uint32
	Person
}

func (e Employee) PrintInfo() {
	fmt.Printf("employee's info: EmployeeID[%v] Name[%v] Age[%v]\n", e.EmployeeID, e.Name, e.Age)
}
