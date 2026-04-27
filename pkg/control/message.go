package control

import "strings"

const (
	FieldSep  = "," // Séparateur de champs
	KeyValSep = "=" // Séparateur clé-valeur
)

// DecoderMessageReseau extrait tous les champs d'un message structuré
// Exemple: ",=type=REQUEST,=ts=42:1"
//
//	→ map["type":"REQUEST", "ts":"42:1"]
func DecoderMessageReseau(msg string) map[string]string {
	result := make(map[string]string)

	if !strings.HasPrefix(msg, ",=") {
		return result
	}

	// Récupérer le séparateur de champs
	fieldSep := msg[0:1]

	// Découper en champs
	allKeyVals := strings.Split(msg[1:], fieldSep)

	for _, keyval := range allKeyVals {
		if len(keyval) < 3 {
			continue
		}

		// Récupérer le séparateur clé-valeur
		kvSep := keyval[0:1]

		// Découper clé-valeur
		parts := strings.Split(keyval[1:], kvSep)
		if len(parts) == 2 {
			result[parts[0]] = parts[1]
		}
	}

	return result
}

// EnrichirMessageLocal crée un message enrichi, i.e. formaté correctement avant la diffusion au réseau
// Exemple: EnrichirMessageLocal("type", "REQUEST", "msg", "foo")
//
//	→ ",=type=REQUEST,=ts=42:1"
func EnrichirMessageLocal(keyVals ...string) string {
	if len(keyVals)%2 != 0 {
		return ""
	}

	var parts []string
	for i := 0; i < len(keyVals); i += 2 {
		key := keyVals[i]
		val := keyVals[i+1]
		part := KeyValSep + key + KeyValSep + val
		parts = append(parts, part)
	}

	return FieldSep + strings.Join(parts, FieldSep)
}

// TrouverValeur recherche une valeur dans un message
//
// Paramètres :
//   - msg : message provenant du réseau dans lequel on cherche la présence de key
//   - key : la clé recherchée, telle que si elle est présente, alors sa valeur associée est retournée
//
// Exemple:
//   - TrouverValeur(",=type=REQUEST,=ts=42:1", "type") → "REQUEST"
func TrouverValeur(msg string, key string) string {
	if len(msg) < 4 {
		return ""
	}

	fieldSep := msg[0:1]
	allKeyVals := strings.Split(msg[1:], fieldSep)

	for _, keyval := range allKeyVals {
		if len(keyval) < 3 {
			continue
		}

		kvSep := keyval[0:1]
		parts := strings.Split(keyval[1:], kvSep)

		if len(parts) == 2 && parts[0] == key {
			return parts[1]
		}
	}

	return ""
}
