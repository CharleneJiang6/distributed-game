package app

// ─── Actions du client Web ────────────────────────────────────────────────────

func (s *Server) traiterActionClient(msg map[string]interface{}) {
	affichage.AffichageE("web", fmt.Sprintf("Action reçue du client: %v", msg))
	actType, _ := msg["type"].(string)

	var req ActionRequest
	switch actType {
	case "EnvoyerSoldats":
		req = ActionRequest{
			Type:   "EnvoyerSoldats",
			j_id:   s.joueurID,
			Src:    int(msg["campSourceID"].(float64)),
			Dst:    int(msg["campDestinationID"].(float64)),
			Qty:    float64(int(msg["nombreSoldats"].(float64))),
		}
	case "DeplacerJoueur":
		req = ActionRequest{
			Type:   "DeplacerJoueur",
			j_id:   s.joueurID,
			Src:    int(msg["campSourceID"].(float64)),
			Dst:    int(msg["campDestinationID"].(float64)),
		}
	default:
		affichage.AffichageW("web", fmt.Sprintf("Action inconnue: %s", actType))
		return
	}

	s.actionReqChan <- req
}

// ─── Exécution séquentielle avec SC ──────────────────────────────────────────

func (s *Server) traiterActions() {
	for req := range s.actionReqChan {
		// Demander la section critique
		s.ecrireControleur(controleur.DemandeSC)
		affichage.AffichageI("web", "attente debutSC...")

		// Attendre l’autorisation
		<-s.debutSCChan
		affichage.AffichageS("web", "debutSC reçu")

		// Exécution locale
		var act action.Action
		var err error
		
		switch req.Type {
		case "EnvoyerSoldats":
			// Format pour TransformerMsgEnAction: "env,qty,site"
			msg := fmt.Sprintf("env,%d,%d", int(req.Qty), req.Dst)
			act, err = action.TransformerMsgEnAction(msg, s.moteur.GetEtat(), req.j_id)
		case "DeplacerJoueur":
			// Format pour TransformerMsgEnAction: "dep,site"
			msg := fmt.Sprintf("dep,%d", req.Dst)
			act, err = action.TransformerMsgEnAction(msg, s.moteur.GetEtat(), req.j_id)
		case "GenererSoldats":
			act = &action.ActionGenererSoldats{
				JoueurID: req.j_id,
				CampID:   req.Camp,
				Quantite: int(req.Qty),
			}
		case "VerifierRespawn":
			act = &action.ActionVerifierRespawn{
				JoueurID: req.j_id,
			}
		default:
			affichage.AffichageW("web", fmt.Sprintf("Type d'action inconnu: %s", req.Type))
			s.ecrireControleur(controleur.FinSC)
			continue
		}
		
		if err != nil {
			affichage.AffichageW("web", fmt.Sprintf("Création action échouée: %v", err))
			s.ecrireControleur(controleur.FinSC)
			continue
		}

		donneesJSON, err := action.TraiterAction(act, s.moteur.GetEtat())
		if err != nil {
			affichage.AffichageE("web", fmt.Sprintf("échec sérialisation réseau: %v", err))
			s.ecrireControleur(controleur.FinSC) // ne pas oublier de libérer la SC
			continue
		}
		act.Executer(s.moteur.GetEtat())
		s.pousserEtat()
		encoded := url.QueryEscape(string(donneesJSON))
		s.ecrireControleur(controleur.Update + encoded)
		s.ecrireControleur(controleur.FinSC)
		affichage.AffichageI("web", "finSC envoyé")
	}
}

// generateSoldiersAutomatically génère automatiquement des soldats toutes les 5 secondes
// La quantité générée = nombre de camps possédés par l'équipe du joueur
func (s *Server) genererSoldatsAuto() {
	ticker := time.NewTicker(5 * time.Second)
	defer ticker.Stop()

	for range ticker.C {
		e := s.moteur.GetEtat()

		// Trouver le joueur actuel
		joueur := e.GetJoueurById(s.joueurID)
		if joueur == nil {
			continue
		}

		// Compter les camps possédés par l'équipe du joueur
		equipeID := joueur.GetEquipeId()
		campsPossedes := 0
		for _, camp := range e.GetCamps() {
			proprioID := camp.GetProprietaireId()
			if proprioID != -1 {
				proprio := e.GetJoueurById(proprioID)
				if proprio != nil && proprio.GetEquipeId() == equipeID {
					campsPossedes++
				}
			}
		}

		// Générer des soldats pour le camp de spawn du joueur
		campApparition := joueur.GetBaseApparitionId()
		affichage.AffichageI("DEBUG", fmt.Sprintf("Génération auto: joueur %d possède %d camps → +%d soldats au camp %d", s.joueurID, campsPossedes, campsPossedes, campApparition))
		if campApparition != -1 && campsPossedes > 0 {
			req := ActionRequest{
				Type: "GenererSoldats",
				j_id: s.joueurID,
				Camp: campApparition,
				Qty:  float64(campsPossedes),
			}
			select {
			case s.actionReqChan <- req:
				affichage.AffichageI("web", fmt.Sprintf("génération auto: +%d soldats au camp %d", campsPossedes, campApparition))
			default:
				affichage.AffichageW("web", "canal actionReqChan plein, génération auto ignorée")
			}
		}
	}
}

// respawnAuto vérifie toutes les secondes si le joueur doit être respawn
func (s *Server) respawnAuto() {
	ticker := time.NewTicker(1 * time.Second)
	defer ticker.Stop()

	for range ticker.C {
		e := s.moteur.GetEtat()

		// Trouver le joueur actuel
		joueur := e.GetJoueurById(s.joueurID)
		if joueur == nil || joueur.GetEstVivant() || joueur.GetEstElimine() {
			continue
		}
		if (time.Now().Unix() > joueur.GetTimerRespawn()) {
			req := ActionRequest{
				Type: "VerifierRespawn",
				j_id: s.joueurID,
			}
			select {
			case s.actionReqChan <- req:
				affichage.AffichageI("web", fmt.Sprintf("vérification respawn pour joueur %d", s.joueurID))
			default:
				affichage.AffichageW("web", "canal actionReqChan plein, vérification respawn ignorée")
			}
		}
	}
}


// ─── Lecture de la sortie du contrôleur ──────────────────────────────────────

func (s *Server) traiterSortieController() {
    scanner := bufio.NewScanner(s.ctrlStdoutReader)
    for scanner.Scan() {
        line := scanner.Text()
        if line == "" {
            continue
        }

        switch {
        case line == controleur.DebutSC:
            select {
            case s.debutSCChan <- struct{}{}:
            default:
                affichage.AffichageW("web", "debutSC reçu mais personne en attente")
            }

        case strings.HasPrefix(line, controleur.SepChamps+controleur.SepCleVal):
            netMsg := convertCtrlIDsToNet(line)
            // envoyer le message aux autres ctrls

        default:
			s.appliquerMessageControle(line)
        }
    }
}


// applyRemoteUpdate traite le payload applicatif renvoyé par le contrôleur.
func (s *Server) appliquerMessageControle(msg string) {
	if strings.HasPrefix(msg, ",=") {
		affichage.AffichageW("web", fmt.Sprintf("payload applicatif inattendu: %s", msg))
		return
	}

	jsonData, err := url.QueryUnescape(msg)
	if err != nil {
		affichage.AffichageE("web", fmt.Sprintf("décodage URL échec: %v", err))
		return
	}

	act, err := action.DecoderActionReseau([]byte(jsonData))
	if err != nil {
		affichage.AffichageE("web", fmt.Sprintf("décodage action échec: %v", err))
		return
	}

	affichage.AffichageI("web", fmt.Sprintf("UPDATE appliqué depuis ctrl: %s", act))
	if s.moteur.ExecuterAction(act) {
		s.pousserEtat()
		affichage.AffichageS("web", "action distante appliquée")
	} else {
		affichage.AffichageE("web", "action distante invalide")
	}
}

