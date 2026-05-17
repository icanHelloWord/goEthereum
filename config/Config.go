package config

import (
	"fmt"
	"log"
	"sync"

	"github.com/spf13/viper"
)

var globalConfig *Config
var once sync.Once

type Config struct {
	Eth    EthConfig    `mapstructure:"eth"`
	Sender SenderConfig `mapstructure:"sender"`
}

type EthConfig struct {
	RpcUrl string `mapstructure:"rpcUrl"`
	Wss    string `mapstructure:"wss"`
}

type SenderConfig struct {
	PrivateKey string `mapstructure:"privateKey"`
}

func LoadConfig() {
	once.Do(func() {
		fmt.Println("======开始加载配置文件======")
		v := viper.New()
		v.SetConfigName("application")
		v.SetConfigType("yaml")
		v.AddConfigPath("./")

		//读取配置文件
		if err := v.ReadInConfig(); err != nil {
			log.Fatalf("加载配置文件失败: %v\n", err)
		}

		//解析配置
		var config Config
		if err := v.Unmarshal(&config); err != nil {
			log.Fatalf("解析配置失败: %v\n", err)
		}

		// 3. 使用配置（类型安全，无字符串拼写错误）
		fmt.Println("https-url:", config.Eth.RpcUrl)
		fmt.Println("wss-url:", config.Eth.Wss)
		globalConfig = &config

	})
}

func GetConfig() *Config {
	return globalConfig
}
