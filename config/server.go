package config

type ServerConfigurations struct {
	Port      string `koanf:"port"`
	DebugMode bool   `koanf:"debug-mode"`
}