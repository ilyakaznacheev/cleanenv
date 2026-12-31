package cleanenv_test

import (
	"fmt"
	"os"

	"github.com/ilyakaznacheev/cleanenv"
)

type Animal struct {
	Name string
}

func (a *Animal) SetValue(name string) error {
	a.Name = name
	return nil
}

func ExampleReadEnv_mapOfStructs() {
	type Config struct {
		Animals map[string]Animal `env:"ANIMALS" env-separator:"|"`
	}

	if old, ok := os.LookupEnv("ANIMALS"); ok {
		defer os.Setenv("ANIMALS", old)
	} else {
		defer os.Unsetenv("ANIMALS")
	}
	if err := os.Setenv("ANIMALS", "dog:Rocky|cat:Jack"); err != nil {
		panic(err)
	}

	var cfg Config
	if err := cleanenv.ReadEnv(&cfg); err != nil {
		panic(err)
	}

	fmt.Println(cfg.Animals["dog"].Name, cfg.Animals["cat"].Name)
	// Output: Rocky Jack
}
