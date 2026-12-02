package app

import "net/http"

type routeRegistrar interface {
	RegisterRoutes(mux *http.ServeMux)
}

func buildRouter(modules ...routeRegistrar) http.Handler {
	api := http.NewServeMux()
	for _, m := range modules {
		m.RegisterRoutes(api)
	}

	root := http.NewServeMux()
	root.Handle("/api/v1/", http.StripPrefix("/api/v1", api))
	return root
}
