package server

import (
	"log"
	"net/http"

	"github.com/AUSogrin/learningTaskFinal/pkg/api"
)

func Start(port string) error {
	api.Init()

	webDir := "./web"

	fs := http.FileServer(http.Dir(webDir))
	http.Handle("/", fs)

	log.Printf("The server is running on the port: %s", port)
	return http.ListenAndServe(":"+port, nil)
}
