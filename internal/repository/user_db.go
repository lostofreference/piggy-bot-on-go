package repository

import (
	"context"

	"github.com/jackc/pgx/v5/pgxpool"
)

type UserRepo struct {
	Pool *pgxpool.Pool
}

func NewUserRepo (p *pgxpool.Pool) *UserRepo {
	return &UserRepo{Pool: p}
} 


func (r *UserRepo) GetBalance(ctx context.Context, name string) (int, error) {
	var balance int

	err := r.Pool.QueryRow(ctx, "SELECT balance FROM users WHERE name=$1", "firstuser").Scan(&balance)

	if err != nil {
		return 0,err
	}

	return balance, nil
} 

func (r *UserRepo) AddBalance(ctx context.Context, name string, amount int) error {
	_, err := r.Pool.Exec(ctx, "UPDATE users SET balance = balance + $1 WHERE name = $2", amount, "firstuser")
	return err
}
