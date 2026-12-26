package usage

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"runtime"
	"strings"

	_ "modernc.org/sqlite" // Registers the pure-Go "sqlite" driver, so builds need no C compiler.
)

// A tableReader reads a source kept in SQLite databases: it finds them and reads each table from its last mark on.
type tableReader struct {
	env    Env
	find   func(Env) []string
	tables []table
	files  map[string]*database
}

// A table holds a source's usage. Its query takes the highest mark read so far, 0 at first, and selects the mark and
// the JSON record of each row to read. Marks only rise, as an id or an update time does. Sources that share a table
// call its parser at once, so the parser keeps no state.
type table struct {
	name, query string
	parse       lineParser
}

// A database is a SQLite file and the mark reached in each of its tables.
type database struct {
	info  os.FileInfo
	marks map[string]int64
}

func newTableReader(env Env, find func(Env) []string, tables ...table) *tableReader {
	return &tableReader{env: env, find: find, tables: tables, files: map[string]*database{}}
}

// read reads each database that exists, and forgets the ones that vanished. A missing database has recorded nothing
// yet. A replaced file is read again from its start; one that is busy or migrating returns its error and is read again
// on the next update.
func (r *tableReader) read(ctx context.Context, add func(event)) (Stats, error) {
	var stats Stats
	var errs []error
	files := map[string]*database{}
	for _, path := range r.find(r.env) {
		info, err := os.Stat(path)
		if err != nil {
			continue
		}
		stats.Places = append(stats.Places, path)
		s := r.files[path]
		if s == nil || !os.SameFile(s.info, info) {
			s = &database{marks: map[string]int64{}}
		}
		s.info = info
		files[path] = s
		malformed, err := r.readDatabase(ctx, path, s.marks, add)
		stats.Malformed += malformed
		if err != nil {
			errs = append(errs, fmt.Errorf("%s: %w", path, err))
		}
	}
	r.files = files
	return stats, errors.Join(errs...)
}

func (r *tableReader) readDatabase(ctx context.Context, path string, marks map[string]int64, add func(event)) (malformed int, err error) {
	db, err := sql.Open("sqlite", readOnlyURI(path))
	if err != nil {
		return 0, fmt.Errorf("open: %w", err)
	}
	defer func() { err = errors.Join(err, db.Close()) }()
	for _, t := range r.tables {
		n, err := t.read(ctx, db, marks, add)
		malformed += n
		if err != nil {
			return malformed, fmt.Errorf("read %s: %w", t.name, err)
		}
	}
	return malformed, nil
}

// read reads the table's rows from its mark on, and raises the mark to the highest once they are read. A table the
// database lacks, as one its harness has not migrated yet may, has nothing to read.
func (t table) read(ctx context.Context, db *sql.DB, marks map[string]int64, add func(event)) (malformed int, err error) {
	var found int
	if err := db.QueryRowContext(ctx, "SELECT count(*) FROM sqlite_master WHERE type = 'table' AND name = ?", t.name).Scan(&found); err != nil || found == 0 {
		return 0, err
	}
	high := marks[t.name]
	rows, err := db.QueryContext(ctx, t.query, high)
	if err != nil {
		return 0, err
	}
	defer func() { err = errors.Join(err, rows.Close()) }()
	for rows.Next() {
		var mark int64
		var record []byte
		if err := rows.Scan(&mark, &record); err != nil {
			return malformed, err
		}
		high = max(high, mark)
		e, err := t.parse(record)
		if err != nil {
			malformed++
		}
		add(e)
	}
	if err := rows.Err(); err != nil {
		return malformed, err
	}
	marks[t.name] = high
	return malformed, nil
}

// readOnlyURI returns a SQLite URI that opens path read-only.
func readOnlyURI(path string) string {
	abs, err := filepath.Abs(path)
	if err != nil {
		abs = path
	}
	p := filepath.ToSlash(abs)
	if runtime.GOOS == "windows" && !strings.HasPrefix(p, "/") {
		p = "/" + p
	}
	return (&url.URL{Scheme: "file", Path: p, RawQuery: "mode=ro"}).String()
}
