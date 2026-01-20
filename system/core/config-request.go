package core

import "github.com/Gofity/gokit"

type xConfigRequest struct {
	ReadTimeout  int `yaml:"read_timeout"`  // Request timeout duration (in milliseconds)
	WriteTimeout int `yaml:"write_timeout"` // Request timeout duration (in milliseconds)
	IdleTimeout  int `yaml:"idle_timeout"`  // Request timeout duration (in milliseconds)
	Timeout      int `yaml:"timeout"`       // Request timeout duration (in milliseconds)
}

func (x *xConfigRequest) sanitize() gokit.Runner {
	return func() (err error) {
		if x.ReadTimeout <= 0 {
			x.ReadTimeout = 10000
		}

		if x.WriteTimeout <= 0 {
			x.WriteTimeout = 10000
		}

		if x.IdleTimeout <= 0 {
			x.IdleTimeout = 2000
		}

		return
	}
}
