package types

import "encoding/json"

// ─── Messages ──────────────────────────────────────────────────────────────────

// ActionRequest représente une action du client
type ActionRequest struct {
	Type     string
	Src      int
	Dst      int
	Qty      float64
	Camp     int
	J_id     int
	Snapshot json.RawMessage
}

// StateUpdate représente l'état du jeu à envoyer au client
type StateUpdate struct {
	Camps     map[int]map[string]interface{} `json:"camps"`
	Joueurs   map[int]map[string]interface{} `json:"joueurs"`
	Timestamp int                            `json:"timestamp"`
}

// ClientPageData pour le rendu du template HTML
type ClientPageData struct {
	JoueurLocalID int
}

// ConfigResponse pour /api/config
type ConfigResponse struct {
	Camps         map[int]map[string]interface{} `json:"camps"`
	Joueurs       map[int]map[string]interface{} `json:"joueurs"`
	JoueurLocalId int                            `json:"joueurLocalId"`
	SiteID        int                            `json:"siteID"`
	Timestamp     int                            `json:"timestamp"`
}

// ConfigRequest pour demander la config au moteur
type ConfigRequest struct {
	ResponseChan chan ConfigResponse
}
