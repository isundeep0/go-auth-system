package db

import (
	"context"
	"log"

	"github.com/jackc/pgx/v5/pgxpool"
)

var Pool *pgxpool.Pool

func InitDB(connStr string) {
	var err error
	Pool, err = pgxpool.New(context.Background(), connStr)
	if err != nil {
		log.Fatal("Unable to connect to Database: ", err)
		return
	}
	log.Println("Connected to Database successfully")
}

func CloseDB() {
	Pool.Close()
}

func CreateUser(user_name, pass_word string) error {
	_, err := Pool.Exec(context.Background(), "INSERT INTO auth.users (username, password_hash) VALUES ($1, $2)", user_name, pass_word)
	return err
}
