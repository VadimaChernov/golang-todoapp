package users_postgres_repository

import (
	core_posgres_pool "github.com/VadimaChernov/golang-todoapp/internal/core/repository/pool"
)

type UsersRepository struct {
	pool core_posgres_pool.Pool
}

func NewUsersRepository(pool core_posgres_pool.Pool) *UsersRepository {

	return &UsersRepository{
		pool: pool,

	}

}
