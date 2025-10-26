package repository

import (
	"context"
	"database/sql"
	"time"

	"github.com/andriilh/belajar-fiber/domain"
	"github.com/doug-martin/goqu/v9"
)

type userRepository struct {
	*baseRepository
}

func NewUser(con *sql.DB) domain.UserRepository {
	return &userRepository{
		baseRepository: &baseRepository{
			db:    goqu.New("default", con),
			table: "books",
		},
	}
}

func (ur userRepository) FindByEmail(ctx context.Context, email string) (result domain.User, err error) {
	dataset := ur.db.From(ur.table).Where(goqu.C("email").Eq(email)).Where(goqu.C("deleted_at").IsNull())
	_, err = dataset.ScanStructContext(ctx, &result)
	return
}

func (ur *userRepository) FindAll(ctx context.Context) (result []domain.User, err error) {
	dataset := ur.db.From(ur.table).Where(goqu.C("deleted_at").IsNull())
	err = dataset.ScanStructsContext(ctx, &result)
	return
}

func (ur *userRepository) FindById(ctx context.Context, id string) (result domain.User, err error) {
	dataset := ur.db.From(ur.table).Where(goqu.C("deleted_at").IsNull()).Where(goqu.C("id").Eq(id))
	_, err = dataset.ScanStructContext(ctx, &result)
	return
}

func (ur *userRepository) Save(ctx context.Context, c *domain.User) error {
	executor := ur.db.Insert(ur.table).Rows(c).Executor()
	_, err := executor.ExecContext(ctx)
	return err
}

func (ur *userRepository) Update(ctx context.Context, c *domain.User) error {
	executor := ur.db.Update(ur.table).Where(goqu.C("id").Eq(c.ID)).Set(c).Executor()
	_, err := executor.ExecContext(ctx)
	return err
}

func (ur *userRepository) Delete(ctx context.Context, id string) error {
	executor := ur.db.Update(ur.table).Where(goqu.C("id").Eq(id)).Set(goqu.Record{"deleted_at": sql.NullTime{Valid: true, Time: time.Now()}}).Executor()
	_, err := executor.ExecContext(ctx)

	return err
}
