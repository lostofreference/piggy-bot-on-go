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
	connStr := "postgres://postgres:secret@localhost:5432/postgres"
	pool, _ := pgxpool.New(ctx, connStr)
	repo := repository.NewUserRepo(pool)
	walletSvc := service.NewWalletService(repo)
	
	
	myToken := "your-token"
    tgbot := handler.NewBotHandler(myToken, walletSvc)

	fmt.Println("бот запущен!")
	tgbot.Start()
}