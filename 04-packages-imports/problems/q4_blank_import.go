package problems

// Blank Import Usage
// import _ "package" means "import for side effects only"

// Common use cases:
// 1. Register a driver: import _ "database/sql/driver"
// 2. Side-effect init: import _ "net/http/pprof"
// 3. Memory profile: import _ "net/http/pprof"

// The blank identifier means we won't use any exported symbols
// but we want the package's init() function to run

// SideEffectOnly prints that init ran
func SideEffectOnly() {
    // In real code, database/sql calls mysql driver's init()
    // which registers the driver - we never call it directly
    // import _ "github.com/go-sql-driver/mysql"
}
