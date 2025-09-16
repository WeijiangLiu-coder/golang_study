package main

import (
	"fmt"
)

//定义一个 Shape 接口，包含 Area() 和 Perimeter() 两个方法。
//然后创建 Rectangle 和 Circle 结构体，实现 Shape 接口。
//在主函数中，创建这两个结构体的实例，并调用它们的 Area() 和 Perimeter() 方法。

type Shape interface {
	Area()
	Perimeter()
}
type Rectangle struct {
	height float64
	width  float64
}

func (r Rectangle) Area() {
	fmt.Println("Area of rectangle is", r.height*r.width)
}
func (r Rectangle) Perimeter() {
	fmt.Println("Perimeter of rectangle is", 2*(r.height+r.width))
}

type Circle struct {
	radius float64
}

func (c Circle) Area() {
	fmt.Println("Area of Circle is", 3.14*c.radius*c.radius)
}
func (c Circle) Perimeter() {
	fmt.Println("Perimeter of Circle is", 2*3.14*c.radius)
}
func main() {
	rec := Rectangle{height: 5, width: 5}
	circ := Circle{radius: 5}
	rec.Perimeter()
	rec.Area()
	circ.Perimeter()
	circ.Area()
}
