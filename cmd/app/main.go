package main

import (
	"context"
	"fmt"
	"postgrestest/internal/handler"
	"postgrestest/internal/repository"

	"postgrestest/internal/service"

	"github.com/jackc/pgx/v5/pgxpool"
)

func main () {
	ctx := context.Background()
	connStr := "postgres://user:pass@localhost:5432/postgres"
	pool, err := pgxpool.New(ctx, connStr)
    if err != nil {
        fmt.Printf("Не удалось создать пул соединений: %v\n", err)
        return
    }
    defer pool.Close()

    if err := pool.Ping(ctx); err != nil {
        fmt.Printf("База недоступна: %v\n", err)
        return
    }
	repo := repository.NewUserRepo(pool)
	walletSvc := service.NewWalletService(repo)
	
	
	myToken := "your-token"
    tgbot := handler.NewBotHandler(myToken, walletSvc)

	fmt.Println("бот запущен!")
	tgbot.Start()
}