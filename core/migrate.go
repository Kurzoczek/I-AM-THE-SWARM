package main

// Schema versioning for the on-disk config and swarm state. A long-lived distributed app that
// updates itself will, sooner or later, change the shape of what it stores – and old and new
// versions run side by side during a rollout. A version number plus ordered migrations give one
// place to evolve the format without nodes misreading each other's data.
//
// Rules:
//   - bump the const when you change the stored shape, and add a migration from the previous number;
//   - migrations run on load, in order, each lifting the data one version;
//   - never downgrade: data written by a NEWER version is left as-is (unknown JSON fields are simply
//     ignored), only logged – so an older binary doesn't corrupt a newer node's file.

const (
	configSchema = 1 // bieżąca wersja formatu config.json
	stateSchema  = 1 // bieżąca wersja formatu state.json
)

// migrateConfig – lifts a loaded Config to the current schema. Returns whether anything changed.
func migrateConfig(c *Config) bool {
	if c.Schema > configSchema {
		logf("Konfiguracja pochodzi z nowszej wersji aplikacji (format %d > %d) – używam jej bez zmian", c.Schema, configSchema)
		return false
	}
	from := c.Schema
	// future migrations: `if c.Schema < 2 { …; c.Schema = 2 }` etc., in order.
	if c.Schema < configSchema {
		c.Schema = configSchema
	}
	if from != c.Schema {
		logf("Zmigrowano konfigurację z formatu %d do %d", from, c.Schema)
		return true
	}
	return false
}

// migrateState – the same for the swarm state loaded from state.json.
func migrateState(s *State) {
	if s.Schema > stateSchema {
		logf("Stan roju pochodzi z nowszej wersji aplikacji (format %d > %d) – używam go bez zmian", s.Schema, stateSchema)
		return
	}
	from := s.Schema
	// future migrations go here, in order.
	if s.Schema < stateSchema {
		s.Schema = stateSchema
	}
	if from != s.Schema {
		logf("Zmigrowano stan roju z formatu %d do %d", from, s.Schema)
	}
}
