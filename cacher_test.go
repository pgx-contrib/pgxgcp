package pgxgcp_test

import (
	"context"
	"fmt"
	"os"
	"time"

	"cloud.google.com/go/datastore"
	"cloud.google.com/go/firestore"
	"cloud.google.com/go/storage"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/pgx-contrib/pgxcache"
	"github.com/pgx-contrib/pgxgcp"
)

func ExampleNewFirestoreQueryCacher() {
	dsn := os.Getenv("PGX_DATABASE_URL")
	if dsn == "" {
		return
	}

	ctx := context.Background()
	config, err := pgxpool.ParseConfig(dsn)
	if err != nil {
		panic(err)
	}

	conn, err := pgxpool.NewWithConfig(ctx, config)
	if err != nil {
		panic(err)
	}
	defer conn.Close()

	client, err := firestore.NewClient(ctx, os.Getenv("GOOGLE_PROJECT_ID"))
	if err != nil {
		panic(err)
	}
	defer client.Close()

	cacher := pgxgcp.NewFirestoreQueryCacher(client, "queries")
	querier := pgxcache.New(
		conn,
		pgxcache.WithCacher(cacher),
		pgxcache.WithMaxLifetime(30*time.Second),
		pgxcache.WithMaxRows(1),
	)

	rows, err := querier.Query(ctx, "SELECT * FROM customer")
	if err != nil {
		panic(err)
	}
	defer rows.Close()

	type Customer struct {
		FirstName string `db:"first_name"`
		LastName  string `db:"last_name"`
	}

	for rows.Next() {
		customer, err := pgx.RowToStructByName[Customer](rows)
		if err != nil {
			panic(err)
		}

		fmt.Println(customer.FirstName)
	}
}

func ExampleNewDatastoreQueryCacher() {
	dsn := os.Getenv("PGX_DATABASE_URL")
	if dsn == "" {
		return
	}

	ctx := context.Background()
	config, err := pgxpool.ParseConfig(dsn)
	if err != nil {
		panic(err)
	}

	conn, err := pgxpool.NewWithConfig(ctx, config)
	if err != nil {
		panic(err)
	}
	defer conn.Close()

	client, err := datastore.NewClient(ctx, os.Getenv("GOOGLE_PROJECT_ID"))
	if err != nil {
		panic(err)
	}
	defer client.Close()

	cacher := pgxgcp.NewDatastoreQueryCacher(client, "queries")
	querier := pgxcache.New(
		conn,
		pgxcache.WithCacher(cacher),
		pgxcache.WithMaxLifetime(30*time.Second),
		pgxcache.WithMaxRows(1),
	)

	rows, err := querier.Query(ctx, "SELECT * FROM customer")
	if err != nil {
		panic(err)
	}
	defer rows.Close()

	type Customer struct {
		FirstName string `db:"first_name"`
		LastName  string `db:"last_name"`
	}

	for rows.Next() {
		customer, err := pgx.RowToStructByName[Customer](rows)
		if err != nil {
			panic(err)
		}

		fmt.Println(customer.FirstName)
	}
}

func ExampleNewStorageQueryCacher() {
	dsn := os.Getenv("PGX_DATABASE_URL")
	if dsn == "" {
		return
	}

	ctx := context.Background()
	config, err := pgxpool.ParseConfig(dsn)
	if err != nil {
		panic(err)
	}

	conn, err := pgxpool.NewWithConfig(ctx, config)
	if err != nil {
		panic(err)
	}
	defer conn.Close()

	client, err := storage.NewClient(ctx)
	if err != nil {
		panic(err)
	}
	defer client.Close()

	cacher := pgxgcp.NewStorageQueryCacher(client, "queries")
	querier := pgxcache.New(
		conn,
		pgxcache.WithCacher(cacher),
		pgxcache.WithMaxLifetime(30*time.Second),
		pgxcache.WithMaxRows(1),
	)

	rows, err := querier.Query(ctx, "SELECT * FROM customer")
	if err != nil {
		panic(err)
	}
	defer rows.Close()

	type Customer struct {
		FirstName string `db:"first_name"`
		LastName  string `db:"last_name"`
	}

	for rows.Next() {
		customer, err := pgx.RowToStructByName[Customer](rows)
		if err != nil {
			panic(err)
		}

		fmt.Println(customer.FirstName)
	}
}
