package paths

import "path/filepath"

type Dirs struct {
	Base     string
	Models   string
	Sessions string
}

func ForBase(base string) Dirs {
	app := filepath.Join(base, "H13Transcriber")
	return Dirs{
		Base:     app,
		Models:   filepath.Join(app, "models"),
		Sessions: filepath.Join(app, "sessions"),
	}
}
