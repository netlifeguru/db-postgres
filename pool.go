package postgres

import (
	"context"
	"fmt"
	"net/url"
	"strings"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/netlifeguru/db"
)

func (c *Connect) CreatePool(cfg db.Config) error {
	cfg = normalizeConfig(cfg)

	identifier := cfg.Identifier
	if identifier == "" {
		return db.ErrEmptyIdentifier
	}

	c.shared.poolsMu.Lock()
	defer c.shared.poolsMu.Unlock()

	if !contains(driverName, c.shared.myConnections) {
		c.shared.myConnections = append(c.shared.myConnections, driverName)
	}

	key := connectionFingerprint(cfg)

	if existing, ok := c.shared.Pools[identifier]; ok {
		if existing.ConfigKey != key {
			return fmt.Errorf("%w: %q", db.ErrPoolIdentifierConflict, identifier)
		}

		existing.Refs++

		c.Identifier = identifier
		c.Host = cfg.Host
		return nil
	}

	var conn *pgxpool.Pool

	if existingShared, ok := c.shared.sharedPools[key]; ok {
		existingShared.Refs++
		conn = existingShared.Connection
	} else {
		created, err := c.connectWithLimits(cfg)
		if err != nil {
			return err
		}

		c.shared.sharedPools[key] = &sharedPool{
			Connection: created,
			Refs:       1,
		}

		conn = created
	}

	c.shared.Pools[identifier] = &Pool{
		Connection: conn,
		Connect:    cfg,
		ConfigKey:  key,
		PoolKey:    key,
		Refs:       1,
	}

	c.Identifier = identifier
	c.Host = cfg.Host

	return nil
}

func (c *Connect) connectWithLimits(cfg db.Config) (*pgxpool.Pool, error) {

	if cfg.MaxConns == 0 {
		cfg.MaxConns = 10
	}

	if cfg.MinConns == 0 {
		cfg.MinConns = 2
	}

	if cfg.MaxConnIdleTime == 0 {
		cfg.MaxConnIdleTime = 5 * time.Minute
	}

	if cfg.HealthCheckPeriod == 0 {
		cfg.HealthCheckPeriod = 30 * time.Second
	}

	if cfg.MaxConnLifetime == 0 {
		cfg.MaxConnLifetime = 1 * time.Hour
	}

	if cfg.ConnectTimeout == 0 {
		cfg.ConnectTimeout = 5 * time.Second
	}

	if c.newPoolHook != nil {
		return c.newPoolHook(cfg)
	}

	if cfg.Port == 26257 && (cfg.SSLMode == "" || strings.EqualFold(cfg.SSLMode, "disable")) {
		cfg.SSLMode = "require"
	}

	u := &url.URL{
		Scheme: "postgres",
		User:   url.UserPassword(cfg.Username, cfg.Password),
		Host:   fmt.Sprintf("%s:%d", cfg.Host, cfg.Port),
		Path:   "/" + cfg.Database,
	}

	q := url.Values{}
	q.Set("sslmode", cfg.SSLMode)
	u.RawQuery = q.Encode()

	poolConfig, err := pgxpool.ParseConfig(u.String())

	if err != nil {
		return nil, fmt.Errorf("parse pool config: %w", err)
	}

	if poolConfig.ConnConfig.RuntimeParams == nil {
		poolConfig.ConnConfig.RuntimeParams = map[string]string{}
	}

	if cfg.TimeZone != "" {
		poolConfig.ConnConfig.RuntimeParams["TimeZone"] = cfg.TimeZone
	}

	poolConfig.MaxConns = cfg.MaxConns
	poolConfig.MinConns = cfg.MinConns
	poolConfig.MaxConnIdleTime = cfg.MaxConnIdleTime
	poolConfig.HealthCheckPeriod = cfg.HealthCheckPeriod
	poolConfig.MaxConnLifetime = cfg.MaxConnLifetime

	ctx, cancel := context.WithTimeout(context.Background(), cfg.ConnectTimeout)
	defer cancel()

	pool, err := pgxpool.NewWithConfig(ctx, poolConfig)

	if err != nil {
		return nil, fmt.Errorf("create pool: %w", err)
	}

	if err := pool.Ping(ctx); err != nil {
		pool.Close()
		return nil, fmt.Errorf("ping db: %w", err)
	}
	return pool, nil
}

func (c *Connect) Connection() (db.Config, *pgxpool.Pool) {
	c.shared.poolsMu.RLock()
	defer c.shared.poolsMu.RUnlock()
	p, ok := c.shared.Pools[c.Identifier]
	if !ok {
		return db.Config{}, nil
	}
	return p.Connect, p.Connection
}

func (c *Connect) closePoolHook(p *pgxpool.Pool) {
	p.Close()
}

func (c *Connect) Close() {
	c.shared.poolsMu.Lock()
	defer c.shared.poolsMu.Unlock()

	if c.Identifier == "" {
		return
	}

	p, ok := c.shared.Pools[c.Identifier]
	if !ok {
		c.Identifier = ""
		return
	}

	if p.Refs > 1 {
		p.Refs--
		c.Identifier = ""
		return
	}

	delete(c.shared.Pools, c.Identifier)

	if shared, ok := c.shared.sharedPools[p.PoolKey]; ok {
		if shared.Refs > 1 {
			shared.Refs--
			c.Identifier = ""
			return
		}

		if shared.Connection != nil {
			c.closePoolHook(shared.Connection)
		}

		delete(c.shared.sharedPools, p.PoolKey)
	}

	c.Identifier = ""
}
