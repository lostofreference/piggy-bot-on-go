package handler

import (
	"fmt"

	"context"
	"log"
	"strconv"
	"strings"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
)

type WalletService interface {
	CheckCanBuy(ctx context.Context, name string, price int) (bool, error)
	GetUserBalance(ctx context.Context, name string) (int, error)
	Deposit(ctx context.Context, name string, amount int) error
}



type BotHandler struct {
	bot *tgbotapi.BotAPI
	svc WalletService
}

func NewBotHandler(token string, svc WalletService) *BotHandler {
bot, err := tgbotapi.NewBotAPI(token)
	if err != nil {
		log.Panic(err)
	}
	return &BotHandler{bot: bot, svc: svc}
}

func (h *BotHandler) Start() {
	u := tgbotapi.NewUpdate(0)
	u.Timeout = 60
	updates := h.bot.GetUpdatesChan(u)

	for update := range updates {
		if update.Message == nil { continue }

		args := strings.Split(update.Message.Text, " ")
		if len(args) == 2 && args[0] == "купить" {
			price, _ := strconv.Atoi(args[1])
			
			canBuy, err := h.svc.CheckCanBuy(context.Background(), "stepan", price)
			
			reply := ""
			if err != nil {
				reply = fmt.Sprintf("Ошибка: %v", err)
			} else if canBuy {
				reply = "Баланса хватает! Можно покупать."
			} 

			msg := tgbotapi.NewMessage(update.Message.Chat.ID, reply)
			h.bot.Send(msg)
		}

		if update.Message.Text == "баланс" {
    balance, err := h.svc.GetUserBalance(context.Background(), "firstuser")
    reply := ""
    if err != nil {
        reply = "не удалось получить баланс "
    } else {
        reply = fmt.Sprintf("твой текущий баланс: %d руб.", balance)
    }
    h.bot.Send(tgbotapi.NewMessage(update.Message.Chat.ID, reply))
}

if len(args) == 2 && args[0] == "пополнить" {
    amount, _ := strconv.Atoi(args[1])
    err := h.svc.Deposit(context.Background(), "firstuser", amount)
    
    reply := "баланс пополнен!"
    if err != nil {
        reply = fmt.Sprintf("Ошибка: %v", err)
    }
    h.bot.Send(tgbotapi.NewMessage(update.Message.Chat.ID, reply))
}
	}
}