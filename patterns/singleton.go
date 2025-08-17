// One instance for the whole program (like a config or logger).
// Use: Global config, DB connection, logger.
package patterns

import "sync"

type Config struct {
	AppName string
}

var once sync.Once
var instance *Config

func GetConfig() *Config {
	once.Do(func() {
		instance = &Config{AppName: "go-practice-project"}
	})
	return instance
}
