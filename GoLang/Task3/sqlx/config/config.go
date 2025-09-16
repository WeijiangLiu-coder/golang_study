package config

import (
	"fmt"
	"github.com/spf13/viper"
)

var cfgReader *configReader

type configReader struct {
	configFile string
	v          *viper.Viper
}

type Config struct {
	DatabaseSettings
}
type DatabaseSettings struct {
	DatabaseURI  string
	DatabaseName string
	Username     string
	Password     string
}

// 获得所有配置
func GetAllConfigValues(configFile string) (config *Config, err error) {
	newConfigReader(configFile)
	if err = cfgReader.v.ReadInConfig(); err != nil {
		fmt.Printf("配置文件读取失败 : %s", err)
		return nil, err
	}

	err = cfgReader.v.Unmarshal(&config)
	if err != nil {
		fmt.Printf("解析配置文件到结构体失败 : %s", err)
		return nil, err
	}

	return config, err
}

// 实例化configReader
func newConfigReader(configFile string) {
	v := viper.GetViper()
	v.SetConfigType("yaml")
	v.SetConfigFile(configFile)
	cfgReader = &configReader{
		configFile: configFile,
		v:          v,
	}
}
