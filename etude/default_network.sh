#!/bin/bash

#Joueur 1
mkfifo /tmp/in_A1 /tmp/out_A1
mkfifo /tmp/in_C1 /tmp/out_C1
mkfifo /tmp/entree_net_1 /tmp/sortie_net_1
#Joueur 2
mkfifo /tmp/in_A2 /tmp/out_A2
mkfifo /tmp/in_C2 /tmp/out_C2
mkfifo /tmp/entree_net_2 /tmp/sortie_net_2

#Joueur 3
mkfifo /tmp/in_A3 /tmp/out_A3
mkfifo /tmp/in_C3 /tmp/out_C3
mkfifo /tmp/entree_net_3 /tmp/sortie_net_3

#Joueur 4
mkfifo /tmp/in_A4 /tmp/out_A4
mkfifo /tmp/in_C4 /tmp/out_C4
mkfifo /tmp/entree_net_4 /tmp/sortie_net_4




# Lancement des sites réseau
./application -n 1 -port 8081 < /tmp/in_A1 > /tmp/out_A1 &
PID_APP1=$!
./controleur -site=1 -nbsites=4 < /tmp/in_C1 > /tmp/out_C1 &
PID_CTR1=$!
./etude/net "1"  < /tmp/entree_net_1 > /tmp/sortie_net_1 &
PID_NET1=$!

./application -n 2 -port 8082 < /tmp/in_A2 > /tmp/out_A2 &
PID_APP2=$!
./controleur -site=2 -nbsites=4 < /tmp/in_C2 > /tmp/out_C2 &
PID_CTR2=$!
./etude/net "2" < /tmp/entree_net_2  > /tmp/sortie_net_2 &
PID_NET2=$!

./application -n 3 -port 8083 < /tmp/in_A3 > /tmp/out_A3 &
PID_APP3=$!
./controleur -site=3 -nbsites=4 < /tmp/in_C3 > /tmp/out_C3 &
PID_CTR3=$!
./etude/net "3" < /tmp/entree_net_3 > /tmp/sortie_net_3 &
PID_NET3=$!

./application -n 4 -port 8084 < /tmp/in_A4 > /tmp/out_A4 &
PID_APP4=$!
./controleur -site=4 -nbsites=4 < /tmp/in_C4 > /tmp/out_C4 &
PID_CTR4=$!
./etude/net "4" < /tmp/entree_net_4 > /tmp/sortie_net_4 &
PID_NET4=$!

sleep 1

# --- SITE 1 ---
# L'App 1 parle à son Contrôleur local
cat /tmp/out_A1 > /tmp/in_C1 &
PID_APP_CTR1=$!
# Le Contrôleur 1 parle à l'App 1 et au Net 1 
cat /tmp/out_C1 | tee /tmp/in_A1 > /tmp/entree_net_1 &
PID_LOCAL1=$!

# --- SITE 2 ---
# L'App 2 parle à son Contrôleur local
cat /tmp/out_A2 > /tmp/in_C2 &
PID_APP_CTR2=$!
# Le Contrôleur 2 parle à l'App 2 et au Net 2
cat /tmp/out_C2 | tee /tmp/in_A2 > /tmp/entree_net_2 &
PID_LOCAL2=$!

# --- SITE 3 ---
# L'App 3 parle à son Contrôleur local
cat /tmp/out_A3 > /tmp/in_C3 &
PID_APP_CTR3=$!
# Le Contrôleur 3 parle à l'App 3 et au Net 3
cat /tmp/out_C3 | tee /tmp/in_A3 > /tmp/entree_net_3 &
PID_LOCAL3=$!

# --- SITE 4  ---
# L'App 4 parle à son Contrôleur local
cat /tmp/out_A4 > /tmp/in_C4 &
PID_APP_CTR4=$!
# Le Contrôleur 4 parle à l'App 4 et retourne au Net 4
cat /tmp/out_C4 | tee /tmp/in_A4 > /tmp/entree_net_4 &
PID_LOCAL4=$!


# Connexion des noeuds
cat /tmp/sortie_net_1 | tee /tmp/entree_net_2 > /tmp/in_C1 &
PID1=$!

cat /tmp/sortie_net_2 | tee /tmp/entree_net_3 > /tmp/in_C2 &
PID2=$!

cat /tmp/sortie_net_3 | tee /tmp/entree_net_4 > /tmp/in_C3 &
PID3=$!

cat /tmp/sortie_net_4 | tee /tmp/entree_net_1 > /tmp/in_C4 &
PID4=$!
