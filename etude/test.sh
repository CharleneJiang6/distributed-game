#!/bin/bash

nettoyer() {

  echo "Nettoyage..."

  killall app 2>/dev/null
  killall tee 2>/dev/null

  rm -f /tmp/entree_app_1
  rm -f /tmp/sortie_app_1
  rm -f /tmp/entree_app_2
  rm -f /tmp/sortie_app_2
  rm -f /tmp/entree_app_3
  rm -f /tmp/sortie_app_3
  rm -f /tmp/entree_app_4
  rm -f /tmp/sortie_app_4

   exit 0

  exit 0
}

trap nettoyer INT QUIT TERM

# Création des tubes nommés
mkfifo /tmp/entree_net_1 /tmp/sortie_net_1
mkfifo /tmp/entree_net_2 /tmp/sortie_net_2
mkfifo /tmp/entree_net_3 /tmp/sortie_net_3
mkfifo /tmp/entree_net_4 /tmp/sortie_net_4

# Lancement des applications
./app "1" "demande d'admission"  \
    < /tmp/entree_net_1 \
    > /tmp/sortie_net_1 &

./app "2" "demande d'admission"  \
    < /tmp/entree_net_2 \
    > /tmp/sortie_net_2 &

./app "3" "demande d'admission" \
    < /tmp/entree_net_3 \
    > /tmp/sortie_net_3 &

./app "4" "demande d'admission" \
    < /tmp/entree_net_4 \
    > /tmp/sortie_net_4 &
sleep 1

# Connexion des noeuds
cat /tmp/sortie_net_1 | tee /tmp/entree_net_2 &
PID1=$!

cat /tmp/sortie_net_2 | tee /tmp/entree_net_1 &
PID2=$!

cat /tmp/sortie_net_3 | tee /tmp/entree_net_4 /tmp/sortie_net_2 &
PID3=$!

cat /tmp/sortie_net_4 | tee /tmp/entree_net_3 &
PID4=$!

wait