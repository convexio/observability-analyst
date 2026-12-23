package chatlog

import (
	"context"
	"database/sql"
	"fmt"
	"net/url"
	"sync"
	"sync/atomic"

	_ "modernc.org/sqlite" // Pure Go SQLite driver; the plugin builds without CGO.
)

type sharedMemory struct {
	db      *sql.DB
	writeMu sync.Mutex
	refs    int
}

// Plugin instances (one per organization) run in one process and share one
// in-memory SQLite database per named pool when PostgreSQL is not configured.
var (
	memoryMu  sync.Mutex
	memoryDBs = map[string]*sharedMemory{}
	memorySeq atomic.Uint64
)

// OpenMemory opens an in-memory SQLite chat database. Passing a non-empty name
// shares the same in-memory database across plugin instances in this process;
// an empty name creates an isolated database.
func OpenMemory(ctx context.Context, name string) (Store, error) {
	if name == "" {
		name = fmt.Sprintf("isolated-%d", memorySeq.Add(1))
	}
	memoryMu.Lock()
	defer memoryMu.Unlock()
	shared := memoryDBs[name]
	if shared == nil {
		dsn := fmt.Sprintf("file:%s?mode=memory&cache=shared&_pragma=busy_timeout(10000)&_txlock=immediate", url.PathEscape(name))
		db, err := sql.Open("sqlite", dsn)
		if err != nil {
			return nil, err
		}
		db.SetMaxOpenConns(1)
		shared = &sharedMemory{db: db}
		s := shared.store(name)
		if err = s.write(ctx, func(tx *sql.Tx) error { return s.migrate(ctx, tx) }); err != nil {
			_ = db.Close()
			return nil, err
		}
		memoryDBs[name] = shared
	}
	shared.refs++
	return shared.store(name), nil
}

func (shared *sharedMemory) store(name string) *sqlStore {
	return &sqlStore{
		db:      shared.db,
		d:       dialect{backend: "in-memory SQLite (configure sessionPostgresDsn for persistent storage)"},
		writeMu: &shared.writeMu,
		close: func() error {
			memoryMu.Lock()
			defer memoryMu.Unlock()
			shared.refs--
			if shared.refs > 0 {
				return nil
			}
			delete(memoryDBs, name)
			return shared.db.Close()
		},
	}
}
