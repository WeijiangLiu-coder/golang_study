package main

import (
	"Web3_HomeWork/GoLang/Task3/sqlx/config"
	"fmt"
	_ "github.com/go-sql-driver/mysql"
	"github.com/jmoiron/sqlx"
	"path/filepath"
	"runtime"
)

// 题目1：使用SQL扩展库进行查询
// 假设你已经使用Sqlx连接到一个数据库，并且有一个 employees 表，包含字段 id 、 name 、 department 、 salary 。
// 要求 ：
// 编写Go代码，使用Sqlx查询 employees 表中所有部门为 "技术部" 的员工信息，并将结果映射到一个自定义的 Employee 结构体切片中。
// 编写Go代码，使用Sqlx查询 employees 表中工资最高的员工信息，并将结果映射到一个 Employee 结构体中。
type Employee struct {
	ID         int     `db:"id"`         // 对应表中的id字段
	Name       string  `db:"name"`       // 对应表中的name字段
	Department string  `db:"department"` // 对应表中的department字段
	Salary     float64 `db:"salary"`     // 对应表中的salary字段（根据实际类型调整）
}

func main() {
	// 获取当前 main.go 文件的绝对路径
	_, filename, _, ok := runtime.Caller(0)
	if !ok {
		panic("无法获取当前文件路径")
	}

	// 计算配置文件的绝对路径
	// 从 main.go 所在目录向上一级（sqlxQuestion1 -> sqlx），再进入 config 目录
	configFile := filepath.Join(filepath.Dir(filename), "../config/config.yaml")
	// 转换为绝对路径（自动处理 ../ 等相对路径）
	absConfigFile, err := filepath.Abs(configFile)
	if err != nil {
		panic(err)
	}

	c, err := config.GetAllConfigValues(absConfigFile)
	if err != nil {
		fmt.Println("GetAllConfigValues->", err)
		return
	}

	fmt.Println(c)

	db, err := sqlx.Open("mysql", c.DatabaseSettings.DatabaseURI)
	if err != nil {
		fmt.Println("sqlx.Open->", err)
		return
	}
	defer db.Close()
	employees := make([]Employee, 0)
	err = db.Select(&employees, "select * from employees where department= ?", "技术部")
	if err != nil {
		fmt.Println("db.Select->", err)
		return
	}
	fmt.Println(employees)
	emp := Employee{}
	err = db.Get(&emp, "select * from employees order by salary desc")

	fmt.Println(emp)
}
