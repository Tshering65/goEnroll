package postgres

import (
	"database/sql"
	"fmt"
	"log"

	_ "github.com/lib/pq"
)

const (
	postgres_host     = "dpg-d7ooc258nd3s739kp0t0-a.singapore-postgres.render.com"
	postgres_port     = "5432"
	postgres_user     = "postgres_admin"
	postgres_password = "NIqanSwSd5k0CqvFrUkhFsgerjhHZhaj"
	postgres_dbname   = "my_db_9j9w"
)

var Db *sql.DB

func init() {
	db_info := fmt.Sprintf(
		"host=%s port=%s user=%s password=%s dbname=%s sslmode=disable",
		postgres_host,
		postgres_port,
		postgres_user,
		postgres_password,
		postgres_dbname,
	)
	var err error
	Db, err = sql.Open("postgres", db_info)
	if err != nil {
		panic(err)
	} else {
		log.Println("Database successfully connected")
	}
}
