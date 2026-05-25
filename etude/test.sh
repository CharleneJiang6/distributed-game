#!/bin/bash

nettoyer() {

  echo "Nettoyage..."

  killall app 2>/dev/null
  killall tee 2>/dev/null

  rm -f /tmp/entree_app_A
  rm -f /tmp/sortie_app_A
  rm -f /tmp/entree_app_B
  rm -f /tmp/sortie_app_B
  rm -f /tmp/entree_app_C
  rm -f /tmp/sortie_app_C
  rm -f /tmp/entree_app_D
  rm -f /tmp/sortie_app_D

   exit 0

  exit 0
}

trap nettoyer INT QUIT TERM

# Création des tubes nommés
mkfifo /tmp/entree_app_A /tmp/sortie_app_A
mkfifo /tmp/entree_app_B /tmp/sortie_app_B
mkfifo /tmp/entree_app_C /tmp/sortie_app_C
mkfifo /tmp/entree_app_D /tmp/sortie_app_D

# Lancement des applications
./app "1" "demande d'admission1"  \
    < /tmp/entree_app_A \
    > /tmp/sortie_app_A &

./app "2" "demande d'admission2"  \
    < /tmp/entree_app_B \
    > /tmp/sortie_app_B &

./app "3" "demande d'admission3" \
    < /tmp/entree_app_C \
    > /tmp/sortie_app_C &

./app "4" "demande d'admission4" \
    < /tmp/entree_app_D \
    > /tmp/sortie_app_D &
sleep 1

# Connexion des noeuds
cat /tmp/sortie_app_A | tee /tmp/entree_app_B &
PID1=$!

cat /tmp/sortie_app_B | tee /tmp/entree_app_A &
PID2=$!

cat /tmp/sortie_app_C | tee /tmp/entree_app_D /tmp/sortie_app_B &
PID3=$!

cat /tmp/sortie_app_D | tee /tmp/entree_app_C &
PID4=$!

wait