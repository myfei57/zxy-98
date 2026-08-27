package console

import (
	"fmt"
	"net/http"
)

var pageFiles = []string{"turbine.html", "grid.html", "seal.html", "alarms.html"}

func (s *Server) pageHandler(name string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		http.ServeFile(w, r, "web/"+name)
	}
}

func pagePath(name string) string {
	return fmt.Sprintf("/pages/%s", name)
}
