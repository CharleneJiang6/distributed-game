// ─── Conversion d'identifiants réseau ↔ contrôleur ──────────────────────────

// convertCtrlIDsToNet convertit les IDs 0‑based → 1‑based (src, dest)
func convertCtrlIDsToNet(msg string) string {
	return replaceIDs(msg, +1)
}

// convertNetIDsToCtrl convertit les IDs 1‑based → 0‑based (src, dest)
func convertNetIDsToCtrl(msg string) string {
	return replaceIDs(msg, -1)
}


func replaceIDs(msg string, delta int) string {
	replacer := func(field string) string {
		kv := strings.SplitN(field, "=", 2)
		if len(kv) != 2 {
			return field
		}
		val, err := strconv.Atoi(kv[1])
		if err != nil {
			return field
		}
		return kv[0] + "=" + strconv.Itoa(val+delta)
	}

	// Découpage selon ",="
	champs := strings.Split(msg, ",=")
	for i, ch := range champs {
		if i == 0 {
			champs[i] = strings.TrimPrefix(ch, ",")
			if champs[i] == "" {
				continue
			}
		}
		if strings.HasPrefix(ch, "src") || strings.HasPrefix(ch, "dest") {
			champs[i] = replacer(ch)
		}
	}
	return strings.Join(champs, ",=")
}