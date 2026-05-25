#!/bin/bash

nettoyer() {
  echo "Nettoyage..."
  killall app 2>/dev/null

  killall tee 2>/dev/null

  \rm -f /tmp/entree_app_A* /tmp/sortie_app_A* /tmp/entree_app_B* /tmp/sortie_app_B*
  exit 0
}

trap nettoyer INT QUIT TERM

# Generating named pipes, one input and one output per node
mkfifo /tmp/entree_app_A /tmp/sortie_app_A
mkfifo /tmp/entree_app_B /tmp/sortie_app_B

./app --ident=node1 < /tmp/entree_app_A > /tmp/sortie_app_A &
./app --ident=node2 < /tmp/entree_app_B > /tmp/sortie_app_B &

# Waiting for the link creation (security delay)
sleep 1 
 
# FIRST TOPOLOGY
# 1 -> 2 and 3
cat /tmp/sortie_app_A | tee /tmp/entree_app_B &
PID1=$!
 
# 2 -> 1, 4 and 5
cat /tmp/sortie_app_B | tee /tmp/entree_app_A &
PID2=$!

