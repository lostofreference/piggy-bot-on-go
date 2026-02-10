package service

import (
	"context"
	"errors"
	"fmt"
)

type WalletRepository interface {
	GetBalance(ctx context.Context, name string) (int, error)
	AddBalance(ctx context.Context, name string, amount int) error
	AddUserIfNotExist(ctx context.Context, name string) error
	Transfer(ctx context.Context, from, to string, amount int) error
	GetHistory(ctx context.Context, name string) ([]string, error)
}

type WalletService struct{
	repo WalletRepository
}

func NewWalletService(r WalletRepository) *WalletService {
return &WalletService{repo: r}
}

func (s *WalletService) GetUserBalance(ctx context.Context,  name string) (int, error) {
	return s.repo.GetBalance(ctx, name)
}

func (s *WalletService) Deposit(ctx context.Context, name string, amount int) error {
	if amount <= 0 {
		return fmt.Errorf("сумма пополнения должна быть больше нуля")
	}
	return s.repo.AddBalance(ctx, name, amount)
}

func (s *WalletService) CheckCanBuy(ctx context.Context, name string, price int) (bool, error) {
	balance, err := s.repo.GetBalance(ctx, name)
	if err != nil {
		return false, fmt.Errorf("не удалось проверить баланс: %w", err)
	}

	if balance < price {
		return false, errors.New("недостаточно средств")
	}

	return true, nil
}

func (s *WalletService) Register(ctx context.Context, name string) error {
	if name == "" {
		return fmt.Errorf("имя не может быть пустым")
	}

	return s.repo.AddUserIfNotExist(ctx,name)
}

func (s *WalletService) Transfer(ctx context.Context, from,to string, amount int) error {
   if from == to {
	return fmt.Errorf("нельзя переводить деньги самому себе xd")
   }

   if amount <= 0 {
	return fmt.Errorf("нельзя переводить отрицательное число равное или меньше нуля")
   }

   return s.repo.Transfer(ctx, from,to ,amount)
}

func (s *WalletService) History(ctx context.Context, name string) ([]string, error) {
	return s.repo.GetHistory(ctx, name)
}