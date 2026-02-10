package handler

import (
	"context"
	"fmt"
	"log"
	"strconv"
	"strings"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
)

type WalletService interface {
	CheckCanBuy(ctx context.Context, name string, price int) (bool, error)
	GetUserBalance(ctx context.Context, name string) (int, error)
	Deposit(ctx context.Context, name string, amount int) error
	Register(ctx context.Context, name string) error
	Transfer(ctx context.Context, from,to string, amount int) error
	History(ctx context.Context, name string) ([]string, error)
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
		if update.Message == nil {
			continue
		}

		ctx := context.Background()
		h.HandleMessage(ctx, update.Message)
	}
}

func (h *BotHandler) reply(chatID int64, text string) {
	msg := tgbotapi.NewMessage(chatID, text)
	if _, err := h.bot.Send(msg); err != nil {
		log.Printf("ошибка отправки сообщения")
	}
}

func (h *BotHandler) HandleMessage(ctx context.Context, msg *tgbotapi.Message) {
	userName := msg.From.UserName
	if userName == "" {
		return
	}

	args := strings.Split(msg.Text, " ")
	command := args[0]

	switch command {
	case "/start":
		err := h.svc.Register(ctx, userName)
		if err != nil {
			h.reply(msg.Chat.ID, "возникла ошибка при регистрации")
			return
		}
		h.reply(msg.Chat.ID, "ку! твой кошелек готов")

	case "/deposit":
		if len(args) < 2 {
			h.reply(msg.Chat.ID, "используй /deposit 100")
			return
		}

		amount, err := strconv.Atoi(args[1])
		if err != nil || amount <= 0 {
			h.reply(msg.Chat.ID, "депозит должен быть больше 0")
			return
		}

		err = h.svc.Deposit(ctx, userName, amount)
		if err != nil {
			h.reply(msg.Chat.ID, "ошибка при депозите")
			return
		}
		h.reply(msg.Chat.ID, fmt.Sprintf("баланс пополнен на %d usd", amount))

	case "/balance":
		balance, err := h.svc.GetUserBalance(ctx, userName)
		if err != nil {
			h.reply(msg.Chat.ID, "ошибка при проверке баланса")
			return
		}
		h.reply(msg.Chat.ID, fmt.Sprintf("ваш текущий баланс %d usd", balance))



	case "/send":
		if len(args) < 3 {
        h.reply(msg.Chat.ID, "используй /send @имя 100")
        return
    }

    toUser := strings.TrimPrefix(args[1], "@")
    amount, err := strconv.Atoi(args[2])
    if err != nil || amount <= 0 {
        h.reply(msg.Chat.ID, "сумма должна быть числом больше 0")
        return
    }

    err = h.svc.Transfer(ctx, userName, toUser, amount)
    if err != nil {
        h.reply(msg.Chat.ID, fmt.Sprintf("ошибка перевода: %v", err))
        return
    }
    h.reply(msg.Chat.ID, fmt.Sprintf("успешно! переведено %d usd пользователю %s", amount, toUser))	



case "/history":
history, err := h.svc.History(ctx, userName)
if err != nil {
        h.reply(msg.Chat.ID, "не удалось получить историю")
        return
    }

    if len(history) == 0 {
        h.reply(msg.Chat.ID, "у тебя пока нет транзакций")
        return
    }

	h.reply(msg.Chat.ID, "последние 10 транзакций:\n" + strings.Join(history, "\n"))
	}



}