package config

import (
	"Web3_HomeWork/GoLang/Task4/Blog/pkg/logger"
	"encoding/json"
	"fmt"
	"github.com/spf13/viper"
)

var (
	cfgReader *Reader
	AppConfig *Configuration
)

type (
	Configuration struct {
		DatabaseSettings
		JwtSettings
		SystemSettings
	}
	// 数据库配置
	DatabaseSettings struct {
		DatabaseURI string
	}
	// jwt配置
	JwtSettings struct {
		SecretKey   string
		ExpireHours int
	}
	SystemSettings struct {
		Host string
		Port int
	}
	// reader
	Reader struct {
		configFile string
		v          *viper.Viper
	}
)

func InitConfig(configFile string) {
	AppConfig = GetAllConfigValues(configFile)
	jsonConfig, _ := json.Marshal(AppConfig)
	logger.Info("AppConfig-> ", "AppConfig", string(jsonConfig))
}

// 获得所有配置
func GetAllConfigValues(configFile string) (config *Configuration) {
	newConfigReader(configFile)
	var err error
	if err = cfgReader.v.ReadInConfig(); err != nil {
		fmt.Printf("配置文件读取失败 : %s", err)
		return nil
	}

	err = cfgReader.v.Unmarshal(&config)
	if err != nil {
		fmt.Printf("解析配置文件到结构体失败 : %s", err)
		return nil
	}

	return config
}

// 实例化configReader
func newConfigReader(configFile string) {
	v := viper.GetViper()
	v.SetConfigType("yaml")
	v.SetConfigFile(configFile)
	cfgReader = &Reader{
		configFile: configFile,
		v:          v,
	}
}
