package cli

import (
	"flag"
	"io"
	"os"
	"path/filepath"

	"github.com/Gofity/gofity/private"
	"github.com/Gofity/gokit"
	"github.com/Gofity/gokit/errors"
)

type xConfig struct {
	exts gokit.Array[string]
}

func (x *xConfig) Run(args gokit.Array[string]) (err error) {
	var path gokit.String

	if out := *flag.String("out", "", "Where to write the configuration file"); out != "" {
		path, ext := gokit.String(out), filepath.Ext(out)

		if !x.exts.Contains(ext) {
			path += ".yml"
		}
	} else {
		path, err = gokit.Path.FromExecutable("config.yml")

		if err != nil {
			return
		}
	}

	if gokit.Path.IsFile(string(path)) {
		force := *flag.Bool("f", false, "Overwrite existing configuration")

		if !force {
			return errors.New("Configuration file already exists")
		}

		err = os.Remove(string(path))

		if err != nil {
			return
		}
	}

	file, err := private.FS.Open("misc/config.demo.yml")

	if err != nil {
		return
	}

	defer file.Close()

	dst, err := os.OpenFile(string(path), os.O_RDWR|os.O_TRUNC, 0755)

	if err != nil {
		return
	}

	defer dst.Close()

	_, err = io.Copy(dst, file)

	return
}

var Config xConfig

func init() {
	Config.exts = gokit.Array[string]{"yml", "yaml"}
}
