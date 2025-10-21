package bootstrap

import (
	"database/sql"
	"fmt"
	"golang-clean/internal/platform/server"
	"golang-clean/internal/platform/storage/mysql"
)

const (
	host = "localhost"
	port = 4444

	dbuser     = "root"
	dbPassword = "root"
	dbHost     = "localhost"
	dbPort     = "3306"
	dbName     = "codely"
)

func Run() error {
	mysqlURI := fmt.Sprintf("%s:%s@tcp(%s:%s)/%s?parseTime=true", dbuser, dbPassword, dbHost, dbPort, dbName)
	db, err := sql.Open("mysql", mysqlURI)
	if err != nil {
		return err
	}

	courseRepository := mysql.NewCourseRepository(db)

	srv := server.New(host, port, courseRepository)

	return srv.Run()
}
