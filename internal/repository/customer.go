package repository

import (
	"context"
	"database/sql"
	"time"

	"github.com/andriilh/belajar-fiber/domain"
	"github.com/doug-martin/goqu/v9"
)

type customerRepository struct {
	db    *goqu.Database
	table string
}

func NewCustomer(con *sql.DB) domain.CustomerRepository {
	return &customerRepository{
		db:    goqu.New("default", con),
		table: "customers",
	}
}

func (cr *customerRepository) FindAll(ctx context.Context) (result []domain.Customer, err error) {
	dataset := cr.db.From(cr.table).Where(goqu.C("deleted_at").IsNull())
	err = dataset.ScanStructsContext(ctx, &result)
	return
}

func (cr *customerRepository) FindById(ctx context.Context, id string) (result domain.Customer, err error) {
	dataset := cr.db.From(cr.table).Where(goqu.C("deleted_at").IsNull()).Where(goqu.C("id").Eq(id))
	_, err = dataset.ScanStructContext(ctx, &result)
	return
}

func (cr *customerRepository) Save(ctx context.Context, c *domain.Customer) error {
	executor := cr.db.Insert(cr.table).Rows(c).Executor()
	_, err := executor.ExecContext(ctx)
	return err
}

func (cr *customerRepository) Update(ctx context.Context, c *domain.Customer) error {
	executor := cr.db.Update(cr.table).Where(goqu.C("id").Eq(c.ID)).Set(c).Executor()
	_, err := executor.ExecContext(ctx)
	return err
}

func (cr *customerRepository) Delete(ctx context.Context, id string) error {
	executor := cr.db.Update(cr.table).Where(goqu.C("id").Eq(id)).Set(goqu.Record{"deleted_at": sql.NullTime{Valid: true, Time: time.Now()}}).Executor()
	_, err := executor.ExecContext(ctx)

	return err
}
