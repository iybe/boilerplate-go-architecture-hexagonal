package database

import (
	"database/sql"
	"errors"
	"fmt"
	"time"

	"github.com/spf13/viper"

	_ "github.com/lib/pq"
)

const (
	DRIVER_NAME = "postgres"
)

type DatabaseConfigs struct {
	Username        string
	Password        string
	Name            string
	Host            string
	Port            string
	MaxIdleConns    int
	MaxOpenConns    int
	ConnMaxIdleTime time.Duration
	ConnMaxLifetime time.Duration
}

func GetDB(configs DatabaseConfigs) *sql.DB {
	db, err := sql.Open(DRIVER_NAME, fmt.Sprintf(
		"user=%s password=%s dbname=%s host=%s port=%s sslmode=%s",
		configs.Username,
		configs.Password,
		configs.Name,
		configs.Host,
		configs.Port,
		"disable",
	))
	if err != nil {
		panic(errors.Join(errors.New("failed to create database"), err))
	}

	if configs.MaxIdleConns != 0 {
		db.SetMaxIdleConns(configs.MaxIdleConns)
	}
	if configs.MaxOpenConns != 0 {
		db.SetMaxOpenConns(configs.MaxOpenConns)
	}
	if configs.ConnMaxIdleTime != 0 {
		db.SetConnMaxIdleTime(configs.ConnMaxIdleTime)
	}
	if configs.ConnMaxLifetime != 0 {
		db.SetConnMaxLifetime(configs.ConnMaxLifetime)
	}

	err = db.Ping()
	if err != nil {
		panic(errors.Join(errors.New("error in ping db"), err))
	}

	return db
}

func CreateDatabaseConfigsFromViper(v *viper.Viper) DatabaseConfigs {
	return DatabaseConfigs{
		Username:        v.GetString("DATABASE_USERNAME"),
		Password:        v.GetString("DATABASE_PASSWORD"),
		Name:            v.GetString("DATABASE_NAME"),
		Host:            v.GetString("DATABASE_HOST"),
		Port:            v.GetString("DATABASE_PORT"),
		MaxIdleConns:    v.GetInt("DATABASE_MAX_IDLE_CONNS"),
		MaxOpenConns:    v.GetInt("DATABASE_MAX_OPEN_CONNS"),
		ConnMaxIdleTime: v.GetDuration("DATABASE_CONN_MAX_IDLE_TIME"),
		ConnMaxLifetime: v.GetDuration("DATABASE_CONN_MAX_LIFE_TIME"),
	}
}
