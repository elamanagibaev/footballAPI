package db

import (
	"database/sql"
	"fmt"
	"log"

	_ "github.com/lib/pq"
	"github.com/spf13/viper"
)

const (
	ErrConnectDB = "Ошибка подключения к БД"
	ErrPingDB    = "БД не отвечает"
	SuccessMsg   = "Подключение к БД успешно"
)

func CheckErr(msg string, err error) {
	if err != nil {
		log.Fatalf("%s: %v", msg, err)
	}
}

func Init() *sql.DB {
	host := viper.GetString("db.host")
	port := viper.GetString("db.port")
	user := viper.GetString("db.user")
	password := viper.GetString("db.password")
	dbname := viper.GetString("db.name")

	psqlInfo := fmt.Sprintf(
		"host=%s port=%s user=%s password=%s dbname=%s sslmode=disable",
		host, port, user, password, dbname,
	)

	db, err := sql.Open("postgres", psqlInfo)
	CheckErr(ErrConnectDB, err)

	CheckErr(ErrPingDB, db.Ping())

	log.Println(SuccessMsg)
	return db
}
