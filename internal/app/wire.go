package app

import (
	"net/http"

	"github.com/byu-oit/golib/data/dbms/postgres"
	"github.com/byu-oit/golib/runtime/experimental/appkit"
)

func Build(cfg Config) (*http.ServeMux, []appkit.Dependency, error) {
	db := postgres.NewDB(cfg.DBName)

	svc := NewUserService(db)
	mux := NewMux(svc)

	dependencies := []appkit.Dependency{db}

	return mux, dependencies, nil
}
