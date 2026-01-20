package core

type xConfigMailSmtpInfo struct {
	From     string `yaml:"from"`
	Host     string `yaml:"host"`
	Port     string `yaml:"port"`
	Username string `yaml:"username"`
	Password string `yaml:"password"`
}

// =================================

type xConfigMailSMTP struct {
	Trigger xConfigMailSmtpInfo `yaml:"trigger"`
	Batch   xConfigMailSmtpInfo `yaml:"batch"`
}

func (x *xConfigMailSMTP) Get(batch ...bool) *xConfigMailSmtpInfo {
	if len(batch) > 0 && batch[0] {
		return &x.Batch
	}

	return &x.Trigger
}
