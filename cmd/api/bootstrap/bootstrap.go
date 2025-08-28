package bootstrap

import "golang-clean/internal/platform/server"

const (
	host = "localhost"
	port = 4444
)

func Run() error {
	srv := server.New(host, port)

	return srv.Run()
}
