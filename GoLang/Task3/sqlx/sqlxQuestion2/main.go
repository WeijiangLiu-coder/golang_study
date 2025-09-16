package main

import (
	"Web3_HomeWork/GoLang/Task3/sqlx/config"
	"fmt"
	_ "github.com/go-sql-driver/mysql"
	"github.com/jmoiron/sqlx"
	"path/filepath"
	"runtime"
)

// 题目2：实现类型安全映射
// 假设有一个 books 表，包含字段 id 、 title 、 author 、 price 。
// 要求 ：
// 定义一个 Book 结构体，包含与 books 表对应的字段。
// 编写Go代码，使用Sqlx执行一个复杂的查询，例如查询价格大于 50 元的书籍，并将结果映射到 Book 结构体切片中，确保类型安全。
type Book struct {
	ID     int     `db:"id"`     // 对应表中id字段（整数类型）
	Title  string  `db:"title"`  // 对应表中title字段（字符串类型）
	Author string  `db:"author"` // 对应表中author字段（字符串类型）
	Price  float64 `db:"price"`  // 对应表中price字段（小数类型）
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
		return
	}
	var books []Book
	err = db.Select(&books, "select * from books where price > ?", "50")
	if err != nil {
		return
	}
	fmt.Println(books)
}
