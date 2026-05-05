
// ─── WebSocket ────────────────────────────────────────────────────────────────

func (s *Server) wsRegister(conn *websocket.Conn) {
	s.wsMu.Lock()
	s.wsClients[conn] = true
	s.wsMu.Unlock()
	affichage.AffichageI("web", fmt.Sprintf("WS client connecté (total: %d)", len(s.wsClients)))
}

func (s *Server) wsUnregister(conn *websocket.Conn) {
	s.wsMu.Lock()
	delete(s.wsClients, conn)
	conn.Close()
	s.wsMu.Unlock()
}



func (s *Server) traiterWs(w http.ResponseWriter, r *http.Request) {
	conn, err := s.upgrader.Upgrade(w, r, nil)
	if err != nil {
		affichage.AffichageE("web", fmt.Sprintf("Erreur WS upgrade: %v", err))
		return
	}
	s.wsRegister(conn)
	defer s.wsUnregister(conn)

	s.pousserEtat()

	for {
		var msg map[string]interface{}
		if err := conn.ReadJSON(&msg); err != nil {
			break
		}
		s.traiterActionClient(msg)
	}
}



// ─── HTTP handlers ────────────────────────────────────────────────────────────

func (s *Server) handleConfig(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	e := s.moteur.GetEtat()

	var campsResp []map[string]interface{}
	for _, c := range e.GetCamps() {
		campsResp = append(campsResp, map[string]interface{}{
			"id":           c.GetId(),
			"nom":          c.GetNom(),
			"nbSoldats":    c.GetNbSoldats(),
			"voisins":      c.GetVoisins(),
			"proprietaire": c.GetProprietaireId(),
		})
	}

	var joueursResp []map[string]interface{}
	for _, j := range e.GetJoueurs() {
		joueursResp = append(joueursResp, map[string]interface{}{
			"id":         j.GetId(),
			"pseudo":     j.GetPseudonyme(),
			"equipe":     j.GetEquipeId(),
			"campActuel": j.GetCampActuelId(),
		})
	}

	json.NewEncoder(w).Encode(map[string]interface{}{
		"camps":         campsResp,
		"joueurs":       joueursResp,
		"joueurLocalId": s.joueurID,
		"siteID":        s.siteID,
		"timestamp":     time.Now().UnixMilli(),
	})
}

func (s *Server) serveHTML(w http.ResponseWriter, r *http.Request) {
	tmpl, err := template.ParseFiles("cmd/web/client.html")
	if err != nil {
		http.Error(w, err.Error(), 500)
		return
	}
	tmpl.Execute(w, ClientPageData{JoueurLocalID: s.joueurID})
}


