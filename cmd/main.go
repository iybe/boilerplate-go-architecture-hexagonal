package main

import (
	"boilerplate-go-architecture-hexagonal/internal/adapter/handler"
	"boilerplate-go-architecture-hexagonal/internal/adapter/repository"
	"boilerplate-go-architecture-hexagonal/internal/adapter/router"
	"boilerplate-go-architecture-hexagonal/internal/core/service"
	pkgBun "boilerplate-go-architecture-hexagonal/pkg/bun"
	pkgDatabase "boilerplate-go-architecture-hexagonal/pkg/database"
	pkgLog "boilerplate-go-architecture-hexagonal/pkg/log"
	pkgViper "boilerplate-go-architecture-hexagonal/pkg/viper"
	"context"
	"database/sql"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/spf13/viper"
	"go.uber.org/dig"
	"go.uber.org/zap/zapcore"
)

const (
	PORT_DEFAULT  = ":8080"
	TIME_SHUTDOWN = 20 * time.Second
)

func main() {
	defer func() {
		if r := recover(); r != nil {
			fmt.Print(r)
		}
	}()

	c := dig.New()

	//base
	c.Provide(pkgViper.GetViper)
	c.Invoke(pkgLog.InitZapLogger)
	c.Provide(pkgDatabase.CreateDatabaseConfigsFromViper)
	c.Provide(pkgDatabase.GetDB)
	c.Provide(pkgBun.GetBun)

	//adapters
	c.Provide(repository.NewUserRepositoryAdapter)

	//services
	c.Provide(service.NewUserService)

	//handlers
	c.Provide(handler.NewUserHandler)

	//server
	c.Provide(router.NewRouter)
	c.Provide(createServer)

	go c.Invoke(startServer)

	err := c.Invoke(func(serv *http.Server, db *sql.DB) {
		quit := make(chan os.Signal, 1)
		signal.Notify(quit, syscall.SIGTERM, syscall.SIGINT)

		<-quit
		pkgLog.L.Info("signal shutdown received, start graceful shutdowm")

		ctx, cancel := context.WithTimeout(context.Background(), TIME_SHUTDOWN)
		defer cancel()

		if err := serv.Shutdown(ctx); err != nil {
			pkgLog.L.Error("server shutdown error", zapcore.Field{Key: "err", Interface: err})
		}

		if err := db.Close(); err != nil {
			pkgLog.L.Error("database shutdown error", zapcore.Field{Key: "err", Interface: err})
		}

		pkgLog.L.Info("end graceful shutdowm")
	})
	if err != nil {
		pkgLog.L.Error("error in shutdown", zapcore.Field{Key: "err", Interface: err})
	}
}

func createServer(v *viper.Viper, router http.Handler) *http.Server {
	port := v.GetString("PORT")
	if port == "" {
		port = PORT_DEFAULT
	}
	return &http.Server{Addr: port, Handler: router}
}

func startServer(serv *http.Server) error {
	pkgLog.L.Info("start server http")
	if err := serv.ListenAndServe(); err != nil {
		pkgLog.L.Error("failed init server", zapcore.Field{Key: "error", Type: zapcore.ErrorType})
		return fmt.Errorf("falha ao iniciar o servidor: %v", err)
	}
	return nil
}
