#!/bin/bash

#nettoyage des processus et des fichiers temporaires en cas d'interruption
nettoyer() {
  echo "Nettoyage..."
  killall app 2>/dev/null
  killall tee 2>/dev/null
  killall cat 2>/dev/null
  \rm -f /tmp/entree* /tmp/sortie* /tmp/pipe_controle_reseau
  echo "Nettoyage terminé. Sortie du script."
  exit 0
}
trap nettoyer INT QUIT TERM

# Création du réseau initial dans le même environnement
source ./test.sh

#Creation d'un pipe de gestion de commande réseau
pipe_controle_reseau="/tmp/pipe_controle_reseau"
mkfifo $pipe_controle_reseau


while read -r commande source destinataire; do
    #suppression des retours chariot éventuels windows
    commande=$(echo "$commande" | tr -d '\r')
    #on ignore les lignes vides
    if [ -z "$commande" ]; then
        continue
    fi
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
            echo "Recherche du PID de routage pour $source dans la variable $nom_var_pid"
            pid_routage=${!nom_var_pid}
            echo "PID de routage pour $source: $pid_routage"


            #recherche du nom du fils 
            if [ -n "$pid_routage" ] && ps -p "$pid_routage" > /dev/null; then
                commande_routage=$(ps -o cmd= -p $pid_routage)
                echo "Commande de routage trouvée pour $source (PID: $pid_routage): $commande_routage"
                #extraire le numéro du fils à partir de la commande de routage
                numero_ancien_fils=$(echo "$commande_routage" | awk -F'_' '{print $NF}')
                echo "Numéro du fils de $source: $numero_ancien_fils"
                #terminer le processus de routage actuel pour le fils
                kill -HUP $pid_routage
            else
                echo "Aucun processus de routage trouvé pour $source ERREUR"
                #retourner l'erreur à la source
                echo "SHELL:AJOUT_ERREUR" > /tmp/entree_net_$source
                continue
            fi

            #demarrer le nouveau site
            ./app "$nouveau_numero" "demande d'admission" \
                < /tmp/entree_net_$nouveau_numero \
                > /tmp/sortie_net_$nouveau_numero &

            eval "PID_APP${nouveau_numero}=$!"
            #envoi de la source au nouveau site
            cat /tmp/sortie_net_$source | tee /tmp/entree_net_$nouveau_numero &
            eval "PID${source}=$!"
            echo "Connexion du fils de $source au nouveau site "
            cat /tmp/sortie_net_$nouveau_numero | tee /tmp/entree_net_$numero_ancien_fils &
            eval "PID${nouveau_numero}=$!"
            echo "Site $nouveau_numero ajouté au réseau avec succès, connecté à $source et a pour fils $numero_ancien_fils"
            echo "SHELL:AJOUT_${nouveau_numero}_OK" > /tmp/entree_net_$source
            ;;
        "SUPPRIMER")
            echo "Tentative de suppression de $destinataire du réseau"
            if [ -z "$destinataire" ]; then
                echo "Aucun destinataire spécifié pour la suppression"
                echo "SHELL:SUPPRIMER_ERREUR" > /tmp/entree_net_$source
                continue
            fi
            #si le destinataire est -1, cela signifie que nous devons supprimer le site parent de la source (panne)
            if [ "$destinataire" -eq -1 ]; then
                max_noeuds=$(ls /tmp/entree_net_* 2>/dev/null | grep -o '[0-9]\+' | sort -n | tail -n 1)
                parent_trouve=""
                for ((i=1; i<=max_noeuds; i++)); do
                    nom_var_route="PID$i"
                    test_pid=${!nom_var_route}
                    if [ -n "$test_pid" ] && ps -p "$test_pid" > /dev/null; then
                        cmd_test=$(ps -o cmd= -p "$test_pid")
                        if echo "$cmd_test" | grep -q "entree_net_${source}$"; then
                            parent_trouve=$i
                            break #parent trouvé
                        fi
                    fi
                done

                #changement du destinataire en parent 
                if [ -n "$parent_trouve" ]; then
                    echo "Le parent de $source est le site $parent_trouve. On cible ce site pour la suppression."
                    destinataire=$parent_trouve
                else
                    echo "ERREUR : Impossible de trouver le parent de $source."
                    echo "SHELL:SUPPRIMER_${destinataire}_ERREUR" > /tmp/entree_net_$source
                    continue
                fi
            fi
            #identification du fils
            nom_var_route_out="PID$destinataire"
            pid_fils=${!nom_var_route_out}
            #verification de l'existence du processus de routage pour le destinataire et de son activité
            if [ -n "$pid_fils" ] && ps -p "$pid_fils" > /dev/null; then
                echo "Processus de routage trouvé pour $destinataire (PID: $pid_fils)"
                cmd_out=$(ps -o cmd= -p $pid_fils)
                echo "Commande de routage pour $destinataire: $cmd_out"
                enfant=$(echo "$cmd_out" | awk -F'_' '{print $NF}')
                echo "Enfant de $destinataire: $enfant"
            else
                echo "Aucun processus de routage trouvé pour $destinataire ERREUR"
                echo "SHELL:SUPPRIMER_${destinataire}_ERREUR" > /tmp/entree_net_$source
                continue
            fi  

            #identification du parent
            max_noeuds=$(ls /tmp/entree_net_* 2>/dev/null | grep -o '[0-9]\+' | sort -n | tail -n 1)
            for ((i=1; i<=max_noeuds; i++)); do
                nom_var_route_in="PID$i"
                test_pid=${!nom_var_route_in}
                if [ -n "$test_pid" ] && ps -p "$test_pid" > /dev/null; then
                    cmd_test=$(ps -o cmd= -p $test_pid)
                    if echo "$cmd_test" | grep -q "entree_net_${destinataire}$"; then
                        echo "Processus de routage parent trouvé pour $destinataire: PID $test_pid, Commande: $cmd_test"
                        parent=$i
                        pid_parent=$test_pid
                        echo "Parent de $destinataire: $parent"
                        break
                    fi
                fi
            done

            #commande pour supprimer un site du réseau
            nom_var_app="PID_APP$destinataire"
            pid_app=${!nom_var_app}
            echo "fermeture du processus de l'application pour $destinataire (PID: $pid_app)"
            kill -HUP $pid_app 2>/dev/null
            echo "coupure des anciens pipes"
            kill -HUP $pid_fils 2>/dev/null
            kill -HUP $pid_parent 2>/dev/null

            #reconnexion du parent au fils de la destination supprimée
            if [ -n "$parent" ] && [ -n "$enfant" ]; then
                echo "Reconnexion du parent $parent au fils $enfant"
                cat /tmp/sortie_net_$parent | tee /tmp/entree_net_$enfant &
                eval "PID${parent}=$!"
            else
                echo "Erreur lors de la reconnexion: parent ou enfant non trouvé"
            fi
            #destruction des pipes du site supprimé
            \rm -f /tmp/entree_net_$destinataire /tmp/sortie_net_$destinataire
            echo "SHELL:SUPPRIMER_${destinataire}_OK" > /tmp/entree_net_$source
            ;;
        *)
            echo "Commande inconnue: $commande"
            ;;

    esac
 done <> "$pipe_controle_reseau"