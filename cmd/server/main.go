package main

import (
	"flag"

	"github.com/vukit/dacose/internal/server/app"
	"github.com/vukit/dacose/internal/server/config"
)

func main() {
	filename := flag.String("c", "configs/local.json", "specifies the path to the configuration file")
	flag.Parse()

	cfg, err := config.New(filename)
	if err != nil {
		panic(err)
	}

	app.Run(cfg)
}
