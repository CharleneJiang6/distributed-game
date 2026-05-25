#!/bin/bash

#nettoyage des processus et des fichiers temporaires en cas d'interruption
nettoyer() {
  echo "Nettoyage..."
  killall app 2>/dev/null
  killall tee 2>/dev/null
  killall cat 2>/dev/null
  \rm -f /tmp/entree* /tmp/sortie* /tmp/pipe_controle_reseau
  exit 0
}
trap nettoyer INT QUIT TERM

# Création du réseau initial dans le même environnement
source ./test.sh

#Creation d'un pipe de gestion de commande réseau
$pipe_controle_reseau="/tmp/pipe_controle_reseau"
mkfifo $pipe_controle_reseau


while read -r commande source; do
    case "$commande" in
        "AJOUT")
            echo "Tentative d'ajout d'un site au réseau par $source"
            #recherche du numero de pipe le plus récent 
            latest_pipe=$(ls /tmp/entree_net_* 2>/dev/null | sort -V | tail -n 1 | awk -F'_' '{print $NF}')
            echo "Dernier numéro de pipe: $latest_pipe"
            nouveau_numero=$((latest_pipe + 1))

            #creation du nouveau pipe pour le nouveau site
            mkfifo /tmp/entree_net_$nouveau_numero /tmp/sortie_net_$nouveau_numero
            
            #recherche du fils de la source pour le connecter au nouveau site
            nom_var_pid="PID$source"
            pid_routage=${!nom_var_pid}

            #recherche du nom du fils 
            if [ -n "$pid_routage" ]; then
                commande_routage=$(ps -o cmd= -p $pid_routage)
                echo "Commande de routage trouvée pour $source (PID: $pid_routage): $commande_routage"
                #extraire le numéro du fils à partir de la commande de routage
                numero_ancien_fils=$(echo "$commande_routage" | awk -F'_' '{print $NF}')
                echo "Numéro du fils de $source: $numero_ancien_fils"
                #terminer le processus de routage actuel pour le fils
                kill -HUP $pid_routage
            else
                echo "Aucun processus de routage trouvé pour $source ERREUR"
                continue
            fi

            #demarrer le nouveau site
            ./app "$nouveau_numero" "demande d'admission" \
                < /tmp/entree_net_$nouveau_numero \
                > /tmp/sortie_net_$nouveau_numero &

            #envoi de la source au nouveau site
            cat /tmp/sortie_net_$source | tee /tmp/entree_net_$nouveau_numero &
            eval "PID${source}=$!"
            echo "Connexion du fils de $source au nouveau site "
            cat /tmp/sortie_net_$nouveau_numero | tee /tmp/entree_net_$numero_ancien_fils &
            eval "PID${nouveau_numero}=$!"
            ;;
        "PARTIR")
            echo "Tentative de départ de $source du réseau"
            # Commande pour faire partir un site du réseau
            \rm -f /tmp/entree_net_$source /tmp/sortie_net_$source
            ;;
        "SUPPRIMER")
            echo "Tentative de suppression de $source du réseau"
            # Commande pour supprimer un site du réseau
            \rm -f /tmp/entree_net_$source /tmp/sortie_net_$source
            ;;
        *)
            echo "Commande inconnue: $commande"
            ;;
    esac
 done < "$pipe_controle_reseau"