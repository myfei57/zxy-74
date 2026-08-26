package console

import "net/http"

func (s *Server) staticHandler() http.Handler {
	return http.FileServer(http.Dir(s.webDir))
}
