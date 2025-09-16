package main

import (
	"Web3_HomeWork/GoLang/Task4/Blog/config"
	"Web3_HomeWork/GoLang/Task4/Blog/internal/router"
	"Web3_HomeWork/GoLang/Task4/Blog/pkg/database"
	"Web3_HomeWork/GoLang/Task4/Blog/pkg/logger"
	"path/filepath"
	"runtime"
	"strconv"
)

func init() {
	// 获取当前 main.go 文件的绝对路径
	_, filename, _, ok := runtime.Caller(0)
	if !ok {
		panic("无法获取当前文件路径")
	}

	// 计算配置文件的绝对路径
	configFile := filepath.Join(filepath.Dir(filename), "../config/config.yaml")
	// 转换为绝对路径（自动处理 ../ 等相对路径）
	absConfigFile, err := filepath.Abs(configFile)
	if err != nil {
		panic(err)
	}
	logger.Info("获取配置文件路径", "absConfigFile", absConfigFile, "configFile", configFile)
	//加载配置
	config.InitConfig(absConfigFile)
	//初始化数据库
	database.InitDatabase()
}

func main() {
	//初始化路由
	mainRouter := router.InitRouter()
	address := config.AppConfig.SystemSettings.Host + ":" + strconv.Itoa(config.AppConfig.SystemSettings.Port)
	logger.Info("系统启动成功，运行在: %s", address)
	err := mainRouter.Run(address)
	if err != nil {
		logger.Error(err.Error())
		return
	}
}
