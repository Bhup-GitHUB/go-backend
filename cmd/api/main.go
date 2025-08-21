package main

import "log"

func main() {
	cfg := config{
		addr: ":3000", //hardcorded for now badme .env se
	}

	app := &application{
		config: cfg,
	}
	log.Fatal(app.run())

}
