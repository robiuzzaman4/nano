package db

import (
	"context"
	"fmt"
	"os"

	"github.com/robiuzzaman4/nano/infra/config"

	"github.com/jackc/pgx/v5"
)

func NewConnection(cfg *config.Config) (*pgx.Conn, error) {

	ctx := context.Background()

	// connect to the database
	conn, err := pgx.Connect(ctx, cfg.DBUrl)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Unable to connect to database: %v\n", err)
		os.Exit(1)
		return nil, err
	}

	fmt.Println("Connection established")

	return conn, nil

}
