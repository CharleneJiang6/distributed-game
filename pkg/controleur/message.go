package controleur

import (
	"strconv"
	"strings"
)

// Message représente un message structuré parsé
type Message struct {
	Brut   string
	Champs map[string]string
}

// ParserMessage parse un message brut en structure Message
func ParserMessage(msg string) *Message {
	champs := make(map[string]string)

	// Vérifier format clé-valeur : doit commencer par ",="
	if len(msg) < 4 || !strings.HasPrefix(msg, SepChamps+SepCleVal) {
		return &Message{Brut: msg, Champs: nil}
	}

	// Découper les paires clé-valeur
	allKeyVals := strings.Split(msg[1:], SepChamps)

	for _, keyVal := range allKeyVals {
		if len(keyVal) < 3 {
			continue
		}

		// Format: =cle=valeur
		tabCleVal := strings.SplitN(keyVal[1:], SepCleVal, 2)
		if len(tabCleVal) == 2 {
			champs[tabCleVal[0]] = tabCleVal[1]
		}
	}

	return &Message{Brut: msg, Champs: champs}
}

// TrouverValeur récupère la valeur associée à une clé
func (m *Message) TrouverValeur(key string) string {
	if m.Champs == nil {
		return ""
	}
	if val, ok := m.Champs[key]; ok {
		return val
	}
	return ""
}

// EstMessageReseau vérifie si c'est un message de réseau
func (m *Message) EstMessageReseau() bool {
	return m.Champs != nil && m.TrouverValeur("type") != ""
}

// EstMessageNet vérifie si c'est un message du net
func (m *Message) EstMessageNet() bool {
	return m.Champs == nil && strings.HasPrefix(m.Brut, "NET_")
}

// EstMessageControle vérifie si c'est un message de contrôle (réseau)
func (m *Message) EstMessageControle() bool {
	return m.Champs != nil && m.TrouverValeur("type") != ""
}

// FormaterMessage crée un message de contrôle formaté
// Exemple: FormaterMessage("type", "REQ", "hlg", "42", "src", "1")
// Produit: ,=type=REQ,=hlg=42,=src=1
func FormaterMessage(clesValeurs ...string) string {
	if len(clesValeurs)%2 != 0 {
		return ""
	}

	var parties []string
	for i := 0; i < len(clesValeurs); i += 2 {
		cle := clesValeurs[i]
		val := clesValeurs[i+1]
		partie := SepCleVal + cle + SepCleVal + val
		parties = append(parties, partie)
	}

	return SepChamps + strings.Join(parties, SepChamps)
}

// FormaterEstampille convertit une estampille en string "(horloge, siteID)"
func FormaterEstampille(horloge, siteID int) string {
	return "(hlg=" + strconv.Itoa(horloge) + ", site=" + strconv.Itoa(siteID) + ")"
}
