package usage

import (
	"path/filepath"
	"strconv"
	"time"
)

// gooseFiles returns Goose's sessions database: under GOOSE_PATH_ROOT/data when that is absolute, or else in Goose's
// data folder, XDG_DATA_HOME/goose (default ~/.local/share/goose) on Linux and macOS and APPDATA/Block/goose/data on
// Windows.
func gooseFiles(env Env) []string {
	if root := env.Getenv("GOOSE_PATH_ROOT"); filepath.IsAbs(root) {
		return []string{filepath.Join(root, "data", "sessions", "sessions.db")}
	}
	return unique([]string{
		filepath.Join(envDir(env, "XDG_DATA_HOME", ".local", "share"), "goose", "sessions", "sessions.db"),
		filepath.Join(envDir(env, "APPDATA", "AppData", "Roaming"), "Block", "goose", "data", "sessions", "sessions.db"),
	})
}

// gooseTable is the usage ledger in Goose's sessions database, one row for each model call. Rows are only ever added,
// under ids that rise. A carried-forward row lumps the usage from before the ledger existed into one row stamped when
// it was written, so it is left out.
var gooseTable = table{"usage_ledger", `SELECT id, json_object('id', id, 'session', session_id, 'created', created_timestamp,
'input', input_tokens, 'output', output_tokens, 'total', total_tokens)
FROM usage_ledger WHERE id > ? AND cost_source IS NOT 'carried_forward' ORDER BY id`, decoded(gooseEvent)}

type gooseRow struct {
	ID      int64  `json:"id"`
	Session string `json:"session"`
	Created int64  `json:"created"` // in Unix seconds
	Input   count  `json:"input"`
	Output  count  `json:"output"`
	Total   count  `json:"total"`
}

// gooseEvent reads a ledger row. Input already holds the cache reads and writes.
func gooseEvent(r *gooseRow) event {
	tokens := sum(r.Input, r.Output)
	if tokens == 0 {
		tokens = int64(r.Total)
	}
	return event{key(strconv.FormatInt(r.ID, 10), r.Session, strconv.FormatInt(r.Created, 10)), time.Unix(r.Created, 0).UTC(), tokens}
}
