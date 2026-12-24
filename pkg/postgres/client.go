package postgres

import (
	"github.com/jackc/pgx/v5/pgxpool"
	"sync"
)

type Client struct {
	configuration *pgxpool.Config
	mutex         sync.Mutex
	pool          *pgxpool.Pool
	closed        bool
}
