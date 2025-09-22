package repository

import (
    "github.com/google/uuid"
    "github.com/jmoiron/sqlx"
    "github.com/saf2k/it-exit-form/backend/auth-service/internal/models"
)

type UserRepo struct {
    db *sqlx.DB
}

func NewUserRepo(db *sqlx.DB) *UserRepo {
    return &UserRepo{db: db}
}

func (r *UserRepo) Create(u *models.User) error {
    query := `
    INSERT INTO users (
        id, employee_id, email, password_hash, first_name, last_name,
        role, status, hire_date
    ) VALUES (
        :id, :employee_id, :email, :password_hash, :first_name, :last_name,
        :role, :status, :hire_date
    )`
    _, err := r.db.NamedExec(query, u)
    return err
}

func (r *UserRepo) GetByEmail(email string) (*models.User, error) {
    var u models.User
    err := r.db.Get(&u, "SELECT * FROM users WHERE email=$1", email)
    return &u, err
}

func (r *UserRepo) GetByID(id uuid.UUID) (*models.User, error) {
    var u models.User
    err := r.db.Get(&u, "SELECT * FROM users WHERE id=$1", id)
    return &u, err
}
