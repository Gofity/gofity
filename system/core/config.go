package core

import (
	"flag"

	"github.com/Gofity/gokit"
)

type xConfig struct {
	xConfigServer `yaml:",inline"`

	URL      gokit.String    `yaml:"url"`
	ENV      gokit.String    `yaml:"env"`    // Environment: This can be `staging` or `live`. Default value is `staging`
	Logger   bool            `yaml:"logger"` // Enable Logger
	Mail     xConfigMail     `yaml:"mail"`
	Addons   xConfigAddons   `yaml:"addons"`
	Database xConfigDatabase `yaml:"database"`
	CORS     xConfigCors     `yaml:"cors"`
	Request  xConfigRequest  `yaml:"request"`
	// Maintenance xConfigMaintenance `yaml:"maintenance"`
	// Storage     xConfigStorage     `yaml:"storage"`
	// Turnstile   xConfigTurnstile   `yaml:"turnstile"`
	// Payment     xConfigPayment     `yaml:"payment"`

	loaded bool
}

func (x *xConfig) Load() gokit.Runner {
	return func() (err error) {
		if x.loaded {
			return
		}

		var yaml gokit.Yaml[xConfig]

		file := *flag.String("config", "", "Path to yml config file")
		file = string(gokit.Path.Expand(gokit.String(file)))

		if file != "" {
			*x, err = yaml.ReadFile(file)
		} else {
			*x, err = yaml.GetConfigFile("config.yml")
		}

		if err != nil {
			return
		}

		x.loaded = true

		return x.sanitize()
	}
}

func (x *xConfig) sanitize() (err error) {
	err = x.parse(xConfigServerOptions{
		DefaultPort: "80",
	})

	if err != nil {
		return
	}

	return gokit.Run(
		x.Database.sanitize(),
		x.Request.sanitize(),
		x.Addons.sanitize(),
	)
}

// ========================================

var Config xConfig
