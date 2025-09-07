package account

import (
	"context"
	"database/sql"

	_ "github.com/lib/pq"
)

type Repository interface {
	Close()
	PutAccount(ctx context.Context, account Account) error
	GetAccountByID(ctx context.Context, id string) (*Account, error)
	ListAccounts(ctx context.Context, skip uint64, take uint64) ([]Account, error)
}

type postgresRespository struct {
	db *sql.DB
}

func NewPostgresRepository(url string) (Repository, error) {
	db, err := sql.Open("postgres", url)
	if err != nil {
		return nil, err
	}

	err = db.Ping()
	if err != nil {
		return nil, err
	}

	return &postgresRespository{
		db: db,
	}, nil
}

func (pr *postgresRespository) Close() {
	pr.db.Close()
}

func (pr *postgresRespository) Ping() error {
	return pr.db.Ping()
}

func (pr *postgresRespository) PutAccount(ctx context.Context, account Account) error {
	_, err := pr.db.ExecContext(ctx, "INSERT INTO accounts(id, name) VALUES($1, $2)", account.ID, account.Name)
	return err
}

func (pr *postgresRespository) GetAccountByID(ctx context.Context, id string) (*Account, error) {
	row := pr.db.QueryRowContext(ctx, "SELECT id, name FROM account WHERE id = $1", id)
	acc := &Account{}
	if err := row.Scan(&acc.ID, &acc.Name); err != nil {
		return nil, err
	}

	return acc, nil
}

func (pr *postgresRespository) ListAccounts(ctx context.Context, skip uint64, take uint64) ([]Account, error) {
	rows, err := pr.db.QueryContext(
		ctx,
		"SELECT id, name FROM accounts ORDER BY id DESC OFFSET $1 LIMIT $2",
		skip,
		take,
	)
	if err != nil {
		return nil, err
	}

	defer rows.Close()

	accounts := []Account{}

	for rows.Next() {
		a := &Account{}
		if err = rows.Scan(&a.ID, &a.Name); err == nil {
			accounts = append(accounts, *a)
		}
	}
	if err = rows.Err(); err != nil {
		return nil, err
	}

	return accounts, nil
}
