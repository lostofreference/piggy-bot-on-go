package service

import (
	"context"
	"errors"
	"fmt"
)

type WalletRepository interface {
	GetBalance(ctx context.Context, name string) (int, error)
	AddBalance(ctx context.Context, name string, amount int) error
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