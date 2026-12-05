package types

type Downstream struct {
	Addr string `yaml:"addr"`
	User string `yaml:"user"`
	Pass string `yaml:"pass"`
}

// Metadata contains contextual information passed to selector plugins during routing.
type Metadata struct {
	From   string
	To     []string
	Origin string
}
type UserConfig struct {
	Email            string       `yaml:"email"`
	Password         string       `yaml:"password"`
	SelectorAlgoPath string       `yaml:"selector_algo_path"`
	Downstreams      []Downstream `yaml:"downstreams"`
}

type Config struct {
	Users []UserConfig `yaml:"users"`
}
