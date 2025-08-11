package initialize

import (
	"fmt"

	"github.com/bawgitne/TranslayExten/global"
	"github.com/spf13/viper"
)



func LoadCongig() {
	viper := viper.New()
	viper.AddConfigPath("./config")
	viper.SetConfigName("local")
	viper.SetConfigType("yaml")

	// read config
	err := viper.ReadInConfig()
	if err != nil {
		panic(fmt.Errorf("failed to read configuration:%w", err))
	}
	// read server config
	fmt.Println("Server port::", viper.GetInt("server.port"))
	fmt.Println("Server port::", viper.GetString("security.jwt.key"))

	if err := viper.Unmarshal(&global.Config); err != nil {
		fmt.Printf("Unable to decode configuration:%v", err)
	}
}
