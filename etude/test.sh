#!/bin/bash

nettoyer() {

  echo "Nettoyage..."

  killall app 2>/dev/null
  killall tee 2>/dev/null

  rm -f /tmp/entree_app_A
  rm -f /tmp/sortie_app_A
  rm -f /tmp/entree_app_B
  rm -f /tmp/sortie_app_B

  exit 0
}

trap nettoyer INT QUIT TERM

# Création des tubes nommés
mkfifo /tmp/entree_app_A /tmp/sortie_app_A
mkfifo /tmp/entree_app_B /tmp/sortie_app_B

# Lancement des applications
./app --ident=A \
    < /tmp/entree_app_A \
    > /tmp/sortie_app_A &

./app --ident=B --parent=A \
    < /tmp/entree_app_B \
    > /tmp/sortie_app_B &

sleep 1

# Connexion des noeuds
cat /tmp/sortie_app_A | tee /tmp/entree_app_B &
PID1=$!

cat /tmp/sortie_app_B | tee /tmp/entree_app_A &
PID2=$!

wait