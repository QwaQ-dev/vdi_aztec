package explorer

// The one place that names the SQLite driver (same pure-Go driver as internal/store).
import _ "modernc.org/sqlite"

const driverName = "sqlite"
