package productRepoPG

import (
	"context"
	"database/sql"
	"errors"
	"mini_project/internal/domain"
)

type ProductRepoPG struct {
	db *sql.DB
}

func NewProductRepoPG(db *sql.DB) *ProductRepoPG { return &ProductRepoPG{db: db} }

func (r *ProductRepoPG) Create(ctx context.Context, p *domain.Product) error {
	q := `INSERT INTO products (name, price, created_at, updated_at) VALUES ($1, $2, $3, $4) RETURNING id`
	row := r.db.QueryRowContext(ctx, q, p.Name, p.Price, p.CreatedAt, p.UpdatedAt)
	if err := row.Scan(&p.ID); err != nil {
		return err
	}
	return nil
}

func (r *ProductRepoPG) GetByID(ctx context.Context, id int64) (*domain.Product, error) {
	q := `SELECT id, name, price, created_at, updated_at FROM products WHERE id = $1`
	p := &domain.Product{}
	row := r.db.QueryRowContext(ctx, q, id)
	if err := row.Scan(&p.ID, &p.Name, &p.Price, &p.CreatedAt, &p.UpdatedAt); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, err
		}
		return nil, err
	}
	return p, nil
}

func (r *ProductRepoPG) GetAll(ctx context.Context, limit, offset int) ([]*domain.Product, error) {
	q := `SELECT id, name, price, created_at, updated_at FROM products ORDER BY id DESC LIMIT $1 OFFSET $2`
	rows, err := r.db.QueryContext(ctx, q, limit, offset)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]*domain.Product, 0)
	for rows.Next() {
		p := &domain.Product{}
		if err := rows.Scan(&p.ID, &p.Name, &p.Price, &p.CreatedAt, &p.UpdatedAt); err != nil {
			return nil, err
		}
		out = append(out, p)
	}
	return out, nil
}

func (r *ProductRepoPG) Update(ctx context.Context, p *domain.Product) error {
	q := `UPDATE products SET name=$1, price=$2, updated_at=$3 WHERE id=$4`
	res, err := r.db.ExecContext(ctx, q, p.Name, p.Price, p.UpdatedAt, p.ID)
	if err != nil {
		return err
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return sql.ErrNoRows
	}
	return nil
}

func (r *ProductRepoPG) Delete(ctx context.Context, id int64) error {
	q := `DELETE FROM products WHERE id=$1`
	res, err := r.db.ExecContext(ctx, q, id)
	if err != nil {
		return err
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return sql.ErrNoRows
	}
	return nil
}
