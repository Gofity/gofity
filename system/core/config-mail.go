package core

type xConfigMail struct {
	Driver string          `yaml:"driver"`
	SMTP   xConfigMailSMTP `yaml:"smtp"`
}
