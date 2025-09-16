package main

import "fmt"

//使用组合的方式创建一个 Person 结构体，包含 Name 和 Age 字段，
//再创建一个 Employee 结构体，组合 Person 结构体并添加 EmployeeID 字段。
//为 Employee 结构体实现一个 PrintInfo() 方法，输出员工的信息。

type Person struct {
	Name string
	Age  int
}
type Employee struct {
	Person
	EmployeeID string
}

func (p Employee) PrintInfo() string {
	return fmt.Sprintf("Name: %s, Age: %d, EmployeeID: %s", p.Name, p.Age, p.EmployeeID)
}
func main() {
	emp1 := Employee{
		Person: Person{
			Name: "xiaoming",
			Age:  18,
		},
		EmployeeID: "xiaoming123",
	}
	fmt.Println(emp1.Name)
	fmt.Println(emp1.Age)
	fmt.Println(emp1.EmployeeID)
	fmt.Println(emp1.PrintInfo())
}
