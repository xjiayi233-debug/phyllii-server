package main

import (
	"log"
	"net/http"

	"github.com/go-kratos/kratos/v2"
	transport "github.com/go-kratos/kratos/v2/transport/http"
)

func main() {
	srv := transport.NewServer(transport.Address(":8001"))
	srv.HandleFunc("/health", func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusNoContent) })
	app := kratos.New(kratos.Name("phyllii.user"), kratos.Server(srv))
	log.Fatal(app.Run())
}
