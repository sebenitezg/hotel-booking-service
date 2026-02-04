package config

type HTTPClientConfigurations struct {
	ServiceURL string `koanf:"service-url"`
	Timeout    int    `koanf:"timeout"`
}
