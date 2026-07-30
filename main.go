package main

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"log"
	"time"

	_ "github.com/jackc/pgx/v5/stdlib"
)

var pool *sql.DB

func main() {

	dsn := "postgres://postgres:password@localhost:5432/auri"

	var err error
	pool, err = sql.Open("pgx", dsn)
	if err != nil {
		log.Fatal(err.Error())
	}
	defer pool.Close()

	pool.SetConnMaxLifetime(30 * time.Minute)
	pool.SetMaxIdleConns(3)
	pool.SetMaxOpenConns(3)

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	err = pool.PingContext(ctx)
	if err != nil {
		log.Fatal(err)
	}

	query(ctx, "Lucas")
}

func query(ctx context.Context, queryName string) {

	var name string
	var age int

	err := pool.QueryRowContext(
		ctx,
		"SELECT name, age FROM test WHERE name=$1",
		queryName,
	).Scan(&name, &age)

	switch {
	case errors.Is(err, sql.ErrNoRows):
		log.Printf("no user with name %s\n", queryName)
	case err != nil:
		log.Fatalf("query error: %v\n", err)
	default:
		fmt.Printf("User %s is %d years old", name, age)
	}

}
