#!/bin/bash
# ============================================================
#Script de lancement
# ============================================================


echo "COMPILATION"
go build -o controleur ./cmd/controleur
go build -o application ./cmd/application
echo "Compilation réussie"



nettoyer() {
  echo "Nettoyage..."
  killall controleur 2>/dev/null
  killall application 2>/dev/null

  killall tee 2>/dev/null
  killall cat 2>/dev/null

  \rm -f /tmp/in* /tmp/out*
  exit 0
}

trap nettoyer INT QUIT TERM


# Joueur 1
mkfifo /tmp/in_A1 /tmp/out_A1
mkfifo /tmp/in_C1 /tmp/out_C1

# Joueur 2
mkfifo /tmp/in_A2 /tmp/out_A2
mkfifo /tmp/in_C2 /tmp/out_C2

# Joueur 3
mkfifo /tmp/in_A3 /tmp/out_A3
mkfifo /tmp/in_C3 /tmp/out_C3

# Joueur 4
mkfifo /tmp/in_A4 /tmp/out_A4
mkfifo /tmp/in_C4 /tmp/out_C4

# App et Contrôleur 1 (Port Web: 8081)
./application -n 1 -port 8081 < /tmp/in_A1 > /tmp/out_A1 &
./controleur -site=1 -nbsites=4 < /tmp/in_C1 > /tmp/out_C1 &

# App et Contrôleur 2 (Port Web: 8082)
./application -n 2 -port 8082 < /tmp/in_A2 > /tmp/out_A2 &
./controleur -site=2 -nbsites=4 < /tmp/in_C2 > /tmp/out_C2 &

# App et Contrôleur 3 (Port Web: 8083)
./application -n 3 -port 8083 < /tmp/in_A3 > /tmp/out_A3 &
./controleur -site=3 -nbsites=4 < /tmp/in_C3 > /tmp/out_C3 &

# App et Contrôleur 4 (Port Web: 8084)
./application -n 4 -port 8084 < /tmp/in_A4 > /tmp/out_A4 &
./controleur -site=4 -nbsites=4 < /tmp/in_C4 > /tmp/out_C4 &


# --- SITE 1 ---
# L'App 1 parle à son Contrôleur local
cat /tmp/out_A1 > /tmp/in_C1 &
# Le Contrôleur 1 parle à l'App 1 et au Contrôleur 2
cat /tmp/out_C1 | tee /tmp/in_A1 > /tmp/in_C2 &

# --- SITE 2 ---
# L'App 2 parle à son Contrôleur local
cat /tmp/out_A2 > /tmp/in_C2 &
# Le Contrôleur 2 parle à l'App 2 et au Contrôleur 3 
cat /tmp/out_C2 | tee /tmp/in_A2 > /tmp/in_C3 &

# --- SITE 3 ---
# L'App 3 parle à son Contrôleur local
cat /tmp/out_A3 > /tmp/in_C3 &
# Le Contrôleur 3 parle à l'App 3 et au Contrôleur 4 
cat /tmp/out_C3 | tee /tmp/in_A3 > /tmp/in_C4 &

# --- SITE 4  ---
# L'App 4 parle à son Contrôleur local
cat /tmp/out_A4 > /tmp/in_C4 &
# Le Contrôleur 4 parle à l'App 4 et retourne au Contrôleur 1 
cat /tmp/out_C4 | tee /tmp/in_A4 > /tmp/in_C1 &

echo "Lancement terminé. Appuyez sur Ctrl+C pour arrêter et nettoyer."

wait