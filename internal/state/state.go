package command

import (
	"github.com/gejisikan/Gator/internal/config"
)

type State struct {
	config *config.Config
}

type Command struct {
	name      string
	arguments []string
}
