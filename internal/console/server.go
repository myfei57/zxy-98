package console

import (
	"fmt"
	"net/http"

	"blasttrt/internal/audit"
	"blasttrt/internal/bypass"
	"blasttrt/internal/dust"
	"blasttrt/internal/governor"
	"blasttrt/internal/grid"
	"blasttrt/internal/guide"
	"blasttrt/internal/lube"
	"blasttrt/internal/ns"
	"blasttrt/internal/seal"
	"blasttrt/internal/store"
	"blasttrt/internal/sync"
	"blasttrt/internal/turbine"

	"github.com/go-chi/chi/v5"
)

type Server struct {
	router   *chi.Mux
	plant    *ns.Plant
	store    *store.Store
	audit    *audit.Service
	turbine  *turbine.Service
	guide    *guide.Service
	lube     *lube.Service
	seal     *seal.Service
	governor *governor.Service
	sync     *sync.Service
	grid     *grid.Service
	bypass   *bypass.Service
	dust     *dust.Service
}

func NewServer(
	st *store.Store,
	plant *ns.Plant,
	au *audit.Service,
	tb *turbine.Service,
	gd *guide.Service,
	lu *lube.Service,
	se *seal.Service,
	gv *governor.Service,
	sc *sync.Service,
	gr *grid.Service,
	bp *bypass.Service,
	du *dust.Service,
) *Server {
	server := &Server{
		plant:    plant,
		store:    st,
		audit:    au,
		turbine:  tb,
		guide:    gd,
		lube:     lu,
		seal:     se,
		governor: gv,
		sync:     sc,
		grid:     gr,
		bypass:   bp,
		dust:     du,
	}
	server.router = server.buildRouter()
	return server
}

func (s *Server) Router() http.Handler {
	return s.router
}

func (s *Server) String() string {
	return fmt.Sprintf("console(%s)", s.store.Root())
}
