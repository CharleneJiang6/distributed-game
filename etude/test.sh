#!/bin/bash

# Création des tubes nommés
mkfifo /tmp/entree_net_1 /tmp/sortie_net_1
mkfifo /tmp/entree_net_2 /tmp/sortie_net_2
mkfifo /tmp/entree_net_3 /tmp/sortie_net_3
mkfifo /tmp/entree_net_4 /tmp/sortie_net_4

# Lancement des applications
./app "1" "demande d'admission"  \
    < /tmp/entree_net_1 \
    > /tmp/sortie_net_1 &
PID_APP1=$!
./app "2" "demande d'admission"  \
    < /tmp/entree_net_2 \
    > /tmp/sortie_net_2 &
PID_APP2=$!
./app "3" "demande d'admission" \
    < /tmp/entree_net_3 \
    > /tmp/sortie_net_3 &
PID_APP3=$!
./app "4" "demande d'admission" \
    < /tmp/entree_net_4 \
    > /tmp/sortie_net_4 &
PID_APP4=$!
sleep 1

# Connexion des noeuds
cat /tmp/sortie_net_1 | tee /tmp/entree_net_2 &
PID1=$!

cat /tmp/sortie_net_2 | tee /tmp/entree_net_3 &
PID2=$!

cat /tmp/sortie_net_3 | tee /tmp/entree_net_4 &
PID3=$!

cat /tmp/sortie_net_4 | tee /tmp/entree_net_1 &
PID4=$!
