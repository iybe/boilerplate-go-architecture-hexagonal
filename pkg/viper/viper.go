package viper

import "github.com/spf13/viper"

func GetViper() *viper.Viper {
	v := viper.New()
	v.AutomaticEnv()
	return v
}
