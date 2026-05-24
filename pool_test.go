package postgres

import (
	"errors"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/netlifeguru/db"
)

func newPoolTestConnect() *Connect {
	return &Connect{
		shared: &sharedState{
			Pools:         make(map[string]*Pool),
			sharedPools:   make(map[string]*sharedPool),
			myConnections: make([]string, 0),
		},
	}
}

func postgresTestConfig(identifier string) db.Config {
	return db.Config{
		Identifier: identifier,
		Host:       "localhost",
		Port:       5432,
		Database:   "app",
		Username:   "user",
		Password:   "secret",
		SSLMode:    "disable",
		TimeZone:   "UTC",
	}
}

func seedPool(c *Connect, cfg db.Config, refs int, sharedRefs int) *Pool {
	cfg.Identifier = normalizeIdentifier(cfg.Identifier)
	key := connectionFingerprint(cfg)

	p := &Pool{
		Connection: nil,
		Connect:    cfg,
		ConfigKey:  key,
		PoolKey:    key,
		Refs:       refs,
	}

	c.shared.Pools[cfg.Identifier] = p
	c.shared.sharedPools[key] = &sharedPool{
		Connection: nil,
		Refs:       sharedRefs,
	}

	c.Identifier = cfg.Identifier
	c.Host = cfg.Host

	return p
}

func TestCreatePoolCreatesPoolWithHook(t *testing.T) {
	t.Parallel()

	createCalls := 0
	c := newPoolTestConnect()
	c.newPoolHook = func(cfg db.Config) (*pgxpool.Pool, error) {
		createCalls++
		return nil, nil
	}

	cfg := postgresTestConfig("main")
	err := c.CreatePool(cfg)
	if err != nil {
		t.Fatalf("CreatePool returned error: %v", err)
	}

	if createCalls != 1 {
		t.Fatalf("expected newPoolHook to be called once, got %d", createCalls)
	}
	if c.Identifier != "main" {
		t.Fatalf("expected identifier main, got %q", c.Identifier)
	}
	if c.Host != "localhost" {
		t.Fatalf("expected host localhost, got %q", c.Host)
	}
	if len(c.shared.Pools) != 1 {
		t.Fatalf("expected 1 logical pool, got %d", len(c.shared.Pools))
	}
	if len(c.shared.sharedPools) != 1 {
		t.Fatalf("expected 1 shared pool, got %d", len(c.shared.sharedPools))
	}

	p := c.shared.Pools["main"]
	if p == nil {
		t.Fatalf("expected pool main")
	}
	if p.Refs != 1 {
		t.Fatalf("expected pool refs 1, got %d", p.Refs)
	}
	if p.ConfigKey == "" || p.PoolKey == "" {
		t.Fatalf("expected config and pool keys, got %#v", p)
	}
	if p.Connect.Identifier != "main" {
		t.Fatalf("expected config identifier main, got %q", p.Connect.Identifier)
	}

	shared := c.shared.sharedPools[p.PoolKey]
	if shared == nil {
		t.Fatalf("expected shared pool")
	}
	if shared.Refs != 1 {
		t.Fatalf("expected shared refs 1, got %d", shared.Refs)
	}
}

func TestCreatePoolBlankIdentifierUsesDefault(t *testing.T) {
	t.Parallel()

	c := newPoolTestConnect()
	c.newPoolHook = func(cfg db.Config) (*pgxpool.Pool, error) {
		return nil, nil
	}

	err := c.CreatePool(postgresTestConfig("   "))
	if err != nil {
		t.Fatalf("CreatePool returned error: %v", err)
	}

	if c.Identifier != "default" {
		t.Fatalf("expected identifier default, got %q", c.Identifier)
	}
	if c.shared.Pools["default"] == nil {
		t.Fatalf("expected default pool")
	}
}

func TestCreatePoolSameIdentifierSameConfigIncrementsRefs(t *testing.T) {
	t.Parallel()

	createCalls := 0
	c := newPoolTestConnect()
	c.newPoolHook = func(cfg db.Config) (*pgxpool.Pool, error) {
		createCalls++
		return nil, nil
	}

	cfg := postgresTestConfig("main")
	if err := c.CreatePool(cfg); err != nil {
		t.Fatalf("first CreatePool returned error: %v", err)
	}
	if err := c.CreatePool(cfg); err != nil {
		t.Fatalf("second CreatePool returned error: %v", err)
	}

	if createCalls != 1 {
		t.Fatalf("expected newPoolHook to be called once, got %d", createCalls)
	}

	p := c.shared.Pools["main"]
	if p == nil {
		t.Fatalf("expected pool main")
	}
	if p.Refs != 2 {
		t.Fatalf("expected pool refs 2, got %d", p.Refs)
	}

	shared := c.shared.sharedPools[p.PoolKey]
	if shared == nil {
		t.Fatalf("expected shared pool")
	}
	if shared.Refs != 1 {
		t.Fatalf("expected shared refs 1 for same identifier, got %d", shared.Refs)
	}
}

func TestCreatePoolSameIdentifierDifferentConfigReturnsConflict(t *testing.T) {
	t.Parallel()

	c := newPoolTestConnect()
	c.newPoolHook = func(cfg db.Config) (*pgxpool.Pool, error) {
		return nil, nil
	}

	cfg1 := postgresTestConfig("main")
	cfg2 := postgresTestConfig("main")
	cfg2.Database = "other"

	if err := c.CreatePool(cfg1); err != nil {
		t.Fatalf("first CreatePool returned error: %v", err)
	}

	err := c.CreatePool(cfg2)
	if !errors.Is(err, db.ErrPoolIdentifierConflict) {
		t.Fatalf("expected ErrPoolIdentifierConflict, got %v", err)
	}

	p := c.shared.Pools["main"]
	if p == nil {
		t.Fatalf("expected original pool")
	}
	if p.Connect.Database != "app" {
		t.Fatalf("expected original database app, got %q", p.Connect.Database)
	}
	if p.Refs != 1 {
		t.Fatalf("expected refs to remain 1, got %d", p.Refs)
	}
	if len(c.shared.sharedPools) != 1 {
		t.Fatalf("expected shared pool count to remain 1, got %d", len(c.shared.sharedPools))
	}
}

func TestCreatePoolDifferentIdentifiersSameConfigSharePool(t *testing.T) {
	t.Parallel()

	createCalls := 0
	c := newPoolTestConnect()
	c.newPoolHook = func(cfg db.Config) (*pgxpool.Pool, error) {
		createCalls++
		return nil, nil
	}

	cfg1 := postgresTestConfig("main")
	cfg2 := postgresTestConfig("readonly")

	if err := c.CreatePool(cfg1); err != nil {
		t.Fatalf("first CreatePool returned error: %v", err)
	}
	if err := c.CreatePool(cfg2); err != nil {
		t.Fatalf("second CreatePool returned error: %v", err)
	}

	if createCalls != 1 {
		t.Fatalf("expected one physical pool create, got %d", createCalls)
	}
	if len(c.shared.Pools) != 2 {
		t.Fatalf("expected 2 logical pools, got %d", len(c.shared.Pools))
	}
	if len(c.shared.sharedPools) != 1 {
		t.Fatalf("expected 1 shared pool, got %d", len(c.shared.sharedPools))
	}

	mainPool := c.shared.Pools["main"]
	readonlyPool := c.shared.Pools["readonly"]
	if mainPool == nil || readonlyPool == nil {
		t.Fatalf("expected both logical pools")
	}
	if mainPool.PoolKey != readonlyPool.PoolKey {
		t.Fatalf("expected pools to share same PoolKey")
	}

	shared := c.shared.sharedPools[mainPool.PoolKey]
	if shared == nil {
		t.Fatalf("expected shared pool")
	}
	if shared.Refs != 2 {
		t.Fatalf("expected shared refs 2, got %d", shared.Refs)
	}
}

func TestCreatePoolDifferentIdentifiersDifferentConfigCreatesDifferentPools(t *testing.T) {
	t.Parallel()

	createCalls := 0
	c := newPoolTestConnect()
	c.newPoolHook = func(cfg db.Config) (*pgxpool.Pool, error) {
		createCalls++
		return nil, nil
	}

	cfg1 := postgresTestConfig("main")
	cfg2 := postgresTestConfig("analytics")
	cfg2.Database = "analytics"

	if err := c.CreatePool(cfg1); err != nil {
		t.Fatalf("first CreatePool returned error: %v", err)
	}
	if err := c.CreatePool(cfg2); err != nil {
		t.Fatalf("second CreatePool returned error: %v", err)
	}

	if createCalls != 2 {
		t.Fatalf("expected two physical pool creates, got %d", createCalls)
	}
	if len(c.shared.Pools) != 2 {
		t.Fatalf("expected 2 logical pools, got %d", len(c.shared.Pools))
	}
	if len(c.shared.sharedPools) != 2 {
		t.Fatalf("expected 2 shared pools, got %d", len(c.shared.sharedPools))
	}

	mainPool := c.shared.Pools["main"]
	analyticsPool := c.shared.Pools["analytics"]
	if mainPool == nil || analyticsPool == nil {
		t.Fatalf("expected both pools")
	}
	if mainPool.PoolKey == analyticsPool.PoolKey {
		t.Fatalf("expected different PoolKey values")
	}
}

func TestCreatePoolPropagatesNewPoolHookError(t *testing.T) {
	t.Parallel()

	wantErr := errors.New("create failed")
	c := newPoolTestConnect()
	c.newPoolHook = func(cfg db.Config) (*pgxpool.Pool, error) {
		return nil, wantErr
	}

	err := c.CreatePool(postgresTestConfig("main"))
	if !errors.Is(err, wantErr) {
		t.Fatalf("expected create error %v, got %v", wantErr, err)
	}
	if len(c.shared.Pools) != 0 {
		t.Fatalf("expected no pools, got %d", len(c.shared.Pools))
	}
	if len(c.shared.sharedPools) != 0 {
		t.Fatalf("expected no shared pools, got %d", len(c.shared.sharedPools))
	}
}

func TestCreatePoolAddsDriverOnce(t *testing.T) {
	t.Parallel()

	c := newPoolTestConnect()
	c.newPoolHook = func(cfg db.Config) (*pgxpool.Pool, error) {
		return nil, nil
	}

	if err := c.CreatePool(postgresTestConfig("main")); err != nil {
		t.Fatalf("first CreatePool returned error: %v", err)
	}
	if err := c.CreatePool(postgresTestConfig("readonly")); err != nil {
		t.Fatalf("second CreatePool returned error: %v", err)
	}

	if len(c.shared.myConnections) != 1 {
		t.Fatalf("expected one driver in myConnections, got %#v", c.shared.myConnections)
	}
	if c.shared.myConnections[0] != "postgres" {
		t.Fatalf("expected postgres driver, got %q", c.shared.myConnections[0])
	}
}

func TestConnectionReturnsCurrentPool(t *testing.T) {
	t.Parallel()

	c := newPoolTestConnect()
	c.newPoolHook = func(cfg db.Config) (*pgxpool.Pool, error) {
		return nil, nil
	}

	cfg := postgresTestConfig("main")
	if err := c.CreatePool(cfg); err != nil {
		t.Fatalf("CreatePool returned error: %v", err)
	}

	gotCfg, gotPool := c.Connection()
	if gotPool != nil {
		t.Fatalf("expected nil pgxpool from test hook, got %#v", gotPool)
	}
	if gotCfg.Identifier != "main" {
		t.Fatalf("expected identifier main, got %q", gotCfg.Identifier)
	}
	if gotCfg.Database != "app" {
		t.Fatalf("expected database app, got %q", gotCfg.Database)
	}
}

func TestConnectionUnknownIdentifierReturnsZeroConfigAndNilConnection(t *testing.T) {
	t.Parallel()

	c := newPoolTestConnect()
	c.Identifier = "missing"

	gotCfg, gotPool := c.Connection()
	if gotPool != nil {
		t.Fatalf("expected nil connection, got %#v", gotPool)
	}
	if gotCfg != (db.Config{}) {
		t.Fatalf("expected zero config, got %#v", gotCfg)
	}
}

func TestCloseEmptyIdentifierDoesNothing(t *testing.T) {
	t.Parallel()

	c := newPoolTestConnect()
	c.Close()

	if len(c.shared.Pools) != 0 {
		t.Fatalf("expected no pools, got %d", len(c.shared.Pools))
	}
	if len(c.shared.sharedPools) != 0 {
		t.Fatalf("expected no shared pools, got %d", len(c.shared.sharedPools))
	}
}

func TestCloseUnknownIdentifierClearsIdentifier(t *testing.T) {
	t.Parallel()

	c := newPoolTestConnect()
	c.Identifier = "missing"

	c.Close()

	if c.Identifier != "" {
		t.Fatalf("expected identifier to be cleared, got %q", c.Identifier)
	}
}

func TestCloseDecrementsLogicalPoolRefs(t *testing.T) {
	t.Parallel()

	c := newPoolTestConnect()
	cfg := postgresTestConfig("main")
	seedPool(c, cfg, 2, 1)

	c.Close()

	if c.Identifier != "" {
		t.Fatalf("expected identifier to be cleared, got %q", c.Identifier)
	}
	p := c.shared.Pools["main"]
	if p == nil {
		t.Fatalf("expected logical pool to remain")
	}
	if p.Refs != 1 {
		t.Fatalf("expected pool refs 1, got %d", p.Refs)
	}
	if len(c.shared.sharedPools) != 1 {
		t.Fatalf("expected shared pool to remain, got %d", len(c.shared.sharedPools))
	}
}

func TestCloseRemovesLastLogicalPoolAndSharedPool(t *testing.T) {
	t.Parallel()

	c := newPoolTestConnect()
	cfg := postgresTestConfig("main")
	seedPool(c, cfg, 1, 1)

	c.Close()

	if c.Identifier != "" {
		t.Fatalf("expected identifier to be cleared, got %q", c.Identifier)
	}
	if len(c.shared.Pools) != 0 {
		t.Fatalf("expected no logical pools, got %d", len(c.shared.Pools))
	}
	if len(c.shared.sharedPools) != 0 {
		t.Fatalf("expected no shared pools, got %d", len(c.shared.sharedPools))
	}
}

func TestCloseSharedPoolWithMultipleLogicalPools(t *testing.T) {
	t.Parallel()

	c := newPoolTestConnect()
	cfg1 := postgresTestConfig("main")
	cfg2 := postgresTestConfig("readonly")
	p1 := seedPool(c, cfg1, 1, 2)
	cfg2.Identifier = normalizeIdentifier(cfg2.Identifier)

	p2 := &Pool{
		Connection: nil,
		Connect:    cfg2,
		ConfigKey:  p1.ConfigKey,
		PoolKey:    p1.PoolKey,
		Refs:       1,
	}
	c.shared.Pools["readonly"] = p2
	c.Identifier = "main"

	c.Close()

	if c.Identifier != "" {
		t.Fatalf("expected identifier to be cleared, got %q", c.Identifier)
	}
	if _, ok := c.shared.Pools["main"]; ok {
		t.Fatalf("expected main pool to be removed")
	}
	if _, ok := c.shared.Pools["readonly"]; !ok {
		t.Fatalf("expected readonly pool to remain")
	}
	if len(c.shared.sharedPools) != 1 {
		t.Fatalf("expected shared pool to remain, got %d", len(c.shared.sharedPools))
	}

	shared := c.shared.sharedPools[p1.PoolKey]
	if shared == nil {
		t.Fatalf("expected shared pool")
	}
	if shared.Refs != 1 {
		t.Fatalf("expected shared refs 1, got %d", shared.Refs)
	}
}

func TestCloseIsIdempotent(t *testing.T) {
	t.Parallel()

	c := newPoolTestConnect()
	cfg := postgresTestConfig("main")
	seedPool(c, cfg, 1, 1)

	c.Close()
	c.Close()

	if c.Identifier != "" {
		t.Fatalf("expected identifier to stay empty, got %q", c.Identifier)
	}
	if len(c.shared.Pools) != 0 {
		t.Fatalf("expected no pools after repeated close, got %d", len(c.shared.Pools))
	}
	if len(c.shared.sharedPools) != 0 {
		t.Fatalf("expected no shared pools after repeated close, got %d", len(c.shared.sharedPools))
	}
}

func TestClosePoolMissingSharedPoolDoesNotPanic(t *testing.T) {
	t.Parallel()

	c := newPoolTestConnect()
	cfg := postgresTestConfig("main")
	p := seedPool(c, cfg, 1, 1)
	delete(c.shared.sharedPools, p.PoolKey)

	c.Close()

	if c.Identifier != "" {
		t.Fatalf("expected identifier to be cleared, got %q", c.Identifier)
	}
	if len(c.shared.Pools) != 0 {
		t.Fatalf("expected logical pool to be removed, got %d", len(c.shared.Pools))
	}
	if len(c.shared.sharedPools) != 0 {
		t.Fatalf("expected no shared pools, got %d", len(c.shared.sharedPools))
	}
}

func TestCloseNilSharedConnectionDoesNotPanic(t *testing.T) {
	t.Parallel()

	c := newPoolTestConnect()
	cfg := postgresTestConfig("main")
	seedPool(c, cfg, 1, 1)

	c.Close()

	if len(c.shared.Pools) != 0 {
		t.Fatalf("expected no logical pools, got %d", len(c.shared.Pools))
	}
	if len(c.shared.sharedPools) != 0 {
		t.Fatalf("expected no shared pools, got %d", len(c.shared.sharedPools))
	}
}
