package command

import (
	"fmt"

	"github.com/gejisikan/Gator/internal/config"
)

type State struct {
	Config *config.Config
}

type Command struct {
	Name      string
	Arguments []string
}

type Commands struct {
	command_func map[string]func(*State, Command) error
}

func NewCommands() *Commands {
	return &Commands{
		command_func: make(map[string]func(*State, Command) error),
	}
}

func (c *Commands) Run(s *State, cmd Command) error {
	if fun, ok := c.command_func[cmd.Name]; ok {
		err := fun(s, cmd)
		if err != nil {
			return err
		}
		return nil
	} else {
		return fmt.Errorf("command is non-existent")
	}
}

func (c *Commands) Register(name string, f func(*State, Command) error) {
	c.command_func[name] = f
}

