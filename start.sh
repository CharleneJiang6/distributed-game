#!/bin/bash

#nettoyage des processus et des fichiers temporaires en cas d'interruption
nettoyer() {
  echo "Nettoyage..."
  killall application 2>/dev/null
  killall controleur 2>/dev/null
  killall net 2>/dev/null
  killall tee 2>/dev/null
  killall cat 2>/dev/null
  \rm -f /tmp/entree* /tmp/sortie* /tmp/pipe_controle_reseau /tmp/in_* /tmp/out_*
  echo "Nettoyage terminé. Sortie du script."
  exit 0
}
trap nettoyer INT QUIT TERM

echo "COMPILATION"
go build -o controleur ./cmd/controleur
go build -o application ./cmd/application
go build -o ./etude/net ./etude/net.go
echo "Compilation réussie"

#creation du réseau initial dans le même environnement
source ./etude/default_network.sh

#creation d'un pipe de gestion de commande réseau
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
            mkfifo /tmp/in_A$nouveau_numero /tmp/out_A$nouveau_numero
            mkfifo /tmp/in_C$nouveau_numero /tmp/out_C$nouveau_numero
            mkfifo /tmp/entree_net_$nouveau_numero /tmp/sortie_net_$nouveau_numero

            
            #recherche du fils de la source pour le connecter au nouveau site
            nom_var_pid="PID$source"
            echo "Recherche du PID de routage pour $source dans la variable $nom_var_pid"
            #indirection pour obtenir le PID de routage à partir du nom de variable (valeur dans PID1, PID2 ...)
            pid_routage=${!nom_var_pid}
            echo "PID de routage pour $source: $pid_routage"


            #recherche du nom du fils 
            if [ -n "$pid_routage" ] && ps -p "$pid_routage" > /dev/null; then
                #recuperation de la commande qui a lancé le PID
                commande_routage=$(ps -o cmd= -p $pid_routage)
                echo "Commande de routage trouvée pour $source (PID: $pid_routage): $commande_routage"
                #extraire le numéro du fils à partir de la commande de routage
                numero_ancien_fils=$(echo "$commande_routage" | awk -F'_' '{print $NF}')
                echo "Numéro du fils de $source: $numero_ancien_fils"
                #terminer le processus de routage actuel pour le fils
                kill -HUP $pid_routage
                #on tue le processus orphelin du fils
                pkill -f "cat /tmp/sortie_net_$source" 2>/dev/null
            else
                echo "Aucun processus de routage trouvé pour $source ERREUR"
                #retourner l'erreur à la source
                echo "SHELL:AJOUT_ERREUR" > /tmp/entree_net_$source
                continue
            fi

            #demarrer le nouveau site
            ./application -n $nouveau_numero -port $((8080 + nouveau_numero)) < /tmp/in_A$nouveau_numero > /tmp/out_A$nouveau_numero &
            eval "PID_APP${nouveau_numero}=$!"
           
            #calcul du nombre de sites pour le nouveau controleur
            nb_sites=$(ls /tmp/entree_net_* 2>/dev/null | wc -l)
            ./controleur -site=$nouveau_numero -nbsites=$nb_sites < /tmp/in_C$nouveau_numero > /tmp/out_C$nouveau_numero &
            eval "PID_CTR${nouveau_numero}=$!"
           
            ./etude/net "$nouveau_numero" < /tmp/entree_net_$nouveau_numero > /tmp/sortie_net_$nouveau_numero &
            eval "PID_NET${nouveau_numero}=$!"

            #cablage local du nouveau site avec son controleur
            cat /tmp/out_A$nouveau_numero > /tmp/in_C$nouveau_numero &
            eval "PID_APP_CTR${nouveau_numero}=$!"
            cat /tmp/out_C$nouveau_numero | tee /tmp/in_A$nouveau_numero > /tmp/entree_net_$nouveau_numero  &
            eval "PID_LOCAL${nouveau_numero}=$!"
            #envoi de la source au nouveau site
            cat /tmp/sortie_net_$source | tee /tmp/entree_net_$nouveau_numero > /tmp/in_C$source &
            eval "PID${source}=$!"
            echo "Connexion du fils de $source au nouveau site "
            cat /tmp/sortie_net_$nouveau_numero | tee /tmp/entree_net_$numero_ancien_fils > /tmp/in_C$nouveau_numero &
            eval "PID${nouveau_numero}=$!"
            echo "Site $nouveau_numero ajouté au réseau avec succès, connecté à $source et a pour fils $numero_ancien_fils"
            sleep 0.1
            #retour de la confirmation à la source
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
                        #recherche du parent de la source (-q -> booleen)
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

            #commande pour supprimer un net du réseau
            nom_var_app="PID_NET$destinataire"
            pid_net=${!nom_var_app}

            #commande pour supprimer un controleur du réseau
            nom_var_ctr="PID_CTR$destinataire"
            pid_ctr=${!nom_var_ctr}

            #commande pour supprimer une application du réseau
            nom_var_app="PID_APP$destinataire"
            pid_app=${!nom_var_app}

            nom_var_local="PID_LOCAL$destinataire"
            pid_local=${!nom_var_local}

            nom_var_app_ctr="PID_APP_CTR$destinataire"
            pid_app_ctr=${!nom_var_app_ctr}

            echo "fermeture du processus du net pour $destinataire (PID: $pid_net)"
            kill -HUP $pid_net 2>/dev/null
            echo "fermeture du processus du controleur pour $destinataire (PID: $pid_ctr)"
            kill -HUP $pid_ctr 2>/dev/null
            echo "fermeture du processus de l'application pour $destinataire (PID: $pid_app)"
            kill -HUP $pid_app 2>/dev/null
            
            echo "coupure des anciens pipes"
            kill -HUP $pid_fils 2>/dev/null
            kill -HUP $pid_parent 2>/dev/null
            kill -HUP $pid_local 2>/dev/null
            kill -HUP $pid_app_ctr 2>/dev/null

            #on tue les processus orphelins 
            pkill -f "cat /tmp/sortie_net_$parent" 2>/dev/null
            pkill -f "cat /tmp/sortie_net_$destinataire" 2>/dev/null
            

            #reconnexion du parent au fils de la destination supprimée
            if [ -n "$parent" ] && [ -n "$enfant" ]; then
                echo "Reconnexion du parent $parent au fils $enfant"
                cat /tmp/sortie_net_$parent | tee /tmp/entree_net_$enfant > /tmp/in_C$parent &
                eval "PID${parent}=$!"
            else
                echo "Erreur lors de la reconnexion: parent ou enfant non trouvé"
            fi
            #destruction des pipes du site supprimé
           \rm -f /tmp/entree_net_$destinataire /tmp/sortie_net_$destinataire /tmp/in_A$destinataire /tmp/out_A$destinataire /tmp/in_C$destinataire /tmp/out_C$destinataire
            if [ "$source" != "$destinataire" ]; then
                echo "SHELL:SUPPRIMER_${destinataire}_OK" > /tmp/entree_net_$source
            fi
            if [ "$source" == "$destinataire" ]; then
                echo "SHELL:SUPPRIMER_${destinataire}_OK" > /tmp/entree_net_$enfant
            fi
            ;;
        *)
            echo "Commande inconnue: $commande"
            ;;

    esac
 done <> "$pipe_controle_reseau"