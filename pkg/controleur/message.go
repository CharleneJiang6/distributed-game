package controleur

import (
	"strings"
)

// Message représente un message structuré parsé
type Message struct {
	Raw    string
	Fields map[string]string
}

// ParseMessage parse un message brut en structure Message
func ParseMessage(msg string) *Message {
	result := make(map[string]string)

	if len(msg) < 4 || !strings.HasPrefix(msg, "/=") {
		return &Message{Raw: msg, Fields: result}
	}

	// Récupérer le séparateur de champs
	sep := msg[0:1]

	// Découper en champs
	allKeyVals := strings.Split(msg[1:], sep)

	for _, keyval := range allKeyVals {
		if len(keyval) < 2 {
			continue
		}
		equ := keyval[0:1]
		tabkeyval := strings.Split(keyval[1:], equ)
		if len(tabkeyval) >= 2 {
			result[tabkeyval[0]] = tabkeyval[1]
		}
	}

	return &Message{Raw: msg, Fields: result}
}

// TrouverValeur récupère la valeur d'une clé dans le message
func (m *Message) TrouverValeur(key string) string {
	if val, ok := m.Fields[key]; ok {
		return val
	}
	return ""
}

// EstMessageControle vérifie si c'est un message de contrôle
func (m *Message) EstMessageControle() bool {
	return m.TrouverValeur("type") != ""
}

// FormatKeyVal formate une paire clé-valeur
func FormatKeyVal(sep, key, val string) string {
	return sep + "=" + key + "=" + val
}

// EncoderMessageControle encode un message de contrôle complet
func EncoderMessageControle(siteID int, typeMsg string, horloge int) string {
	sep := SeparateurChamps

	msg := FormatKeyVal(sep, "type", typeMsg)
	msg += FormatKeyVal(sep, "hlg", string(rune(horloge)))
	msg += FormatKeyVal(sep, "src", string(rune(siteID)))

	return msg
}


