package config

const (
	DefaultConfigName = ".bitrix-copy.yaml"
	DefaultDebounceMs = 200
)

type Config struct {
	Mappings   []Mapping `yaml:"mappings"`
	Ignore     []string  `yaml:"ignore"`
	DebounceMs int       `yaml:"debounceMs"`
}

type Mapping struct {
	From string `yaml:"from"`
	To   string `yaml:"to"`
}

type LoadedConfig struct {
	Config      Config
	Path        string
	ProjectRoot string
}
