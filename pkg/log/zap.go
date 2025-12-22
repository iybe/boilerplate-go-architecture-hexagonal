package log

import (
	"errors"

	"github.com/spf13/viper"
	"go.uber.org/zap"
)

var L *zap.Logger

func InitZapLogger(v *viper.Viper) {
	env := v.GetString("ENVIRONMENT")
	switch env {
	case "prd":
		logger, err := zap.NewProduction()
		if err != nil {
			panic(errors.Join(errors.New("error init zap logger"), err))
		}

		L = logger
	default:
		logger, err := zap.NewDevelopment()
		if err != nil {
			panic(errors.Join(errors.New("error init zap logger"), err))
		}

		L = logger
	}

}
