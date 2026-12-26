package usage

import (
	"fmt"
	"path/filepath"
)

// openCodeFiles returns OpenCode's databases: OPENCODE_DB, or opencode.db and the opencode-CHANNEL.db of other
// release channels in its data folder.
func openCodeFiles(env Env) []string {
	return dataDatabases(env, "opencode", "OPENCODE_DB", "opencode-*.db")
}

// kiloFiles returns Kilo Code's databases, which keep OpenCode's layout under Kilo's name: KILO_DB, or kilo.db,
// kilo-CHANNEL.db, and the opencode-CHANNEL.db a channel build keeps when one exists, in its data folder.
func kiloFiles(env Env) []string {
	return dataDatabases(env, "kilo", "KILO_DB", "kilo-*.db", "opencode-*.db")
}

// dataDatabases returns the database an environment variable names, relative to the app's data folder unless
// absolute, or else app.db and the files matching patterns there. The data folder is XDG_DATA_HOME/app, default
// ~/.local/share/app, on every system.
func dataDatabases(env Env, app, variable string, patterns ...string) []string {
	base := filepath.Join(envDir(env, "XDG_DATA_HOME", ".local", "share"), app)
	if name := env.Getenv(variable); name != "" {
		if !filepath.IsAbs(name) {
			name = filepath.Join(base, name)
		}
		return []string{name}
	}
	out := []string{filepath.Join(base, app+".db")}
	for _, pattern := range patterns {
		out = append(out, glob(filepath.Join(base, pattern))...)
	}
	return unique(out)
}

// openCodeTables are the tables OpenCode, and Kilo Code, its fork, keep messages in, marked by their update times. A
// database has either or both. The message table keeps a message's role in its data.
var openCodeTables = []table{
	{"session_message", "SELECT time_updated, data FROM session_message WHERE time_updated >= ? AND type = 'assistant'", openCodeParser(false)},
	{"message", "SELECT time_updated, data FROM message WHERE time_updated >= ?", openCodeParser(true)},
}

type openCodeData struct {
	Role       string `json:"role"`
	ProviderID string `json:"providerID"`
	ModelID    string `json:"modelID"`
	Model      *struct {
		ID         string `json:"id"`
		ProviderID string `json:"providerID"`
	} `json:"model"` // the session_message table's form of providerID and modelID
	Time struct {
		Created   count `json:"created"`
		Completed count `json:"completed"`
	} `json:"time"`
	Tokens *struct {
		Total     count `json:"total"`
		Input     count `json:"input"`
		Output    count `json:"output"`
		Reasoning count `json:"reasoning"`
		Cache     struct {
			Read  count `json:"read"`
			Write count `json:"write"`
		} `json:"cache"`
	} `json:"tokens"`
}

// openCodeParser reads a completed assistant message's tokens, checking the role in the data when checkRole is set. A
// fork copies a session's messages under new ids with their times and tokens, so the key is the call's model, times,
// and tokens, which the copy shares.
func openCodeParser(checkRole bool) lineParser {
	return decoded(func(d *openCodeData) event {
		if (checkRole && d.Role != assistant) || d.Time.Completed == 0 || d.Tokens == nil {
			return event{}
		}
		provider, model := d.ProviderID, d.ModelID
		if d.Model != nil {
			provider, model = d.Model.ProviderID, d.Model.ID
		}
		t := d.Tokens
		tokens := int64(t.Total)
		if tokens == 0 {
			tokens = sum(t.Input, t.Output, t.Reasoning, t.Cache.Read, t.Cache.Write)
		}
		id := key(provider, model, fmt.Sprint(d.Time.Created, d.Time.Completed, t.Total, t.Input, t.Output, t.Reasoning, t.Cache.Read, t.Cache.Write))
		return event{id, timeFromMillis(int64(d.Time.Completed)), tokens}
	})
}
