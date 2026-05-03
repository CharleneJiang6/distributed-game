#!/bin/bash
# ============================================================
# Lancement du jeu SR05 — 4 sites en graphe complet
# ============================================================

set -e

BINARY="./web"

cleanup() {
  echo ""
  echo "⏹  Arrêt des sites..."
  kill $PID1 $PID2 $PID3 $PID4 2>/dev/null
  wait $PID1 $PID2 $PID3 $PID4 2>/dev/null
  echo "✅ Tous les sites arrêtés."
  exit 0
}

trap cleanup INT QUIT TERM

# ── Compilation ─────────────────────────────────────────────
echo "🔨 Compilation..."
go build -o web ./cmd/web
echo "✅ Compilation réussie"

# ── Lancement des 4 sites ────────────────────────────────────
echo ""
echo "🚀 Lancement des 4 sites..."

$BINARY -site=1 -joueur=1 -port=8081 &
PID1=$!
echo "  ✅ Site 1 — http://localhost:8081  (Joueur 1 / Bleu)"

$BINARY -site=2 -joueur=2 -port=8082 &
PID2=$!
echo "  ✅ Site 2 — http://localhost:8082  (Joueur 2 / Bleu)"

$BINARY -site=3 -joueur=3 -port=8083 &
PID3=$!
echo "  ✅ Site 3 — http://localhost:8083  (Joueur 3 / Rouge)"

$BINARY -site=4 -joueur=4 -port=8084 &
PID4=$!
echo "  ✅ Site 4 — http://localhost:8084  (Joueur 4 / Rouge)"

echo ""
echo "============================================"
echo "  Joueur 1 (Bleu)  → http://localhost:8081"
echo "  Joueur 2 (Bleu)  → http://localhost:8082"
echo "  Joueur 3 (Rouge) → http://localhost:8083"
echo "  Joueur 4 (Rouge) → http://localhost:8084"
echo "============================================"
echo ""
echo "  Les sites se connectent entre eux via les"
echo "  ports TCP 9001–9004 (graphe complet)."
echo ""
echo "  ⏸  Ctrl+C pour tout arrêter"
echo ""

wait