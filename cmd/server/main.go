package main

import (
	"flag"
	"log"

	"github.com/go-kratos/kratos/v2"

	"go-start-layout-kratos/internal/biz"
	"go-start-layout-kratos/internal/server"
)

func main() {
	addr := flag.String("addr", "127.0.0.1:8000", "HTTP listen address")
	flag.Parse()
	greeter := biz.NewGreeter("Hello")
	srv := server.NewHTTP(*addr, greeter)
	app := kratos.New(kratos.Name("greeter"), kratos.Server(srv))
	if err := app.Run(); err != nil {
		log.Fatal(err)
	}
}
