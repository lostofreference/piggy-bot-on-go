package repository

import (
	"context"
	"fmt"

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

    err := r.Pool.QueryRow(ctx, "SELECT balance FROM users WHERE name=$1", name).Scan(&balance)

    if err != nil {
        return 0,err
    }

    return balance, nil
} 

func (r *UserRepo) Transfer(ctx context.Context, from, to string, amount int) error {
	tx, err := r.Pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)


	var exists bool
	err = tx.QueryRow(ctx, "SELECT EXISTS(SELECT 1 FROM users WHERE name = $1)", to).Scan(&exists)
	if err != nil {
		return err
	}
	if !exists {
		return fmt.Errorf("пользователь %s еще не зарегистрирован", to)
	}

	var fromBalance int
	err = tx.QueryRow(ctx, "SELECT balance FROM users WHERE name = $1 FOR UPDATE", from).Scan(&fromBalance)
	if err != nil {
		return fmt.Errorf("отправитель не найден")
	}

	if fromBalance < amount {
		return fmt.Errorf("недостаточно средств (баланс: %d)", fromBalance)
	}

	_, err = tx.Exec(ctx, "INSERT INTO transactions (sender_name, receiver_name, amount) VALUES ($1, $2, $3)", from, to, amount)
    if err != nil {
        return err
    }

	_, err = tx.Exec(ctx, "UPDATE users SET balance = balance - $1 WHERE name = $2", amount, from)
	if err != nil {
		return err
	}

	_, err = tx.Exec(ctx, "UPDATE users SET balance = balance + $1 WHERE name = $2", amount, to)
	if err != nil {
		return err
	}

	return tx.Commit(ctx)
}

func (r *UserRepo) AddBalance(ctx context.Context, name string, amount int) error {
    _, err := r.Pool.Exec(ctx, "UPDATE users SET balance = balance + $1 WHERE name = $2", amount, name)
    return err
}

func (r *UserRepo) AddUserIfNotExist(ctx context.Context, name string) error {
    query := `
    INSERT INTO users(name,balance)
    VALUES($1, 0)
    ON CONFLICT (name) DO NOTHING
    `

  _, err := r.Pool.Exec(ctx,query,name)
  return err
}

func (r *UserRepo) GetHistory(ctx context.Context, name string) ([]string, error) {
	query := `
		SELECT sender_name, receiver_name, amount 
		FROM transactions 
		WHERE sender_name = $1 OR receiver_name = $1 
		ORDER BY created_at DESC 
		LIMIT 10`

	rows, err := r.Pool.Query(ctx, query, name)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var history []string
	for rows.Next() {
		var from, to string
		var amount int
		if err := rows.Scan(&from, &to, &amount); err != nil {
			continue
		}

		var line string
		if from == name {
			line = fmt.Sprintf("отправлено @%s: %d usd", to, amount)
		} else {
			line = fmt.Sprintf("получено от @%s: %d usd", from, amount)
		}
		history = append(history, line)
	}
	return history, nil
}