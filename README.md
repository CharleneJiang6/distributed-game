# SR05 - Jeu de Stratégie Distribué

Un jeu stratégique multi-joueurs en temps réel avec synchronisation distribuée utilisant un algorithme de file d'attente répartie avec estampille pour garantir la cohérence d'état entre plusieurs nœuds.

## Description

Ce projet implémente un jeu de stratégie où les joueurs contrôlent des camps et des armées. Le système est distribué sur plusieurs sites, avec une synchronisation garantie via un contrôleur distribué gérant les sections critiques.

## But du Jeu

Ce jeu de stratégie en temps réel (RTS) disputé en équipe (**2 contre 2**) a pour objectif final: la **domination totale** de la carte et l'**élimination définitive** de l'équipe adverse.

* **Les Alliances :** Les 4 joueurs sont répartis en deux factions rivales : l'équipe **Bleue** (Joueurs 1 et 2) et l'équipe **Rouge** (Joueurs 3 et 4). Une coopération entre alliés doit être mise en place afin que les attaques et les défenses soient parfaitement coordonnées.
* **Le Contrôle du Territoire :** L'économie du jeu est basée sur la conquête. L'influence de chaque équipe doit être étendue par la capture de camps neutres ou ennemis. Plus le nombre de camps contrôlés est grand, plus la capacité de production de soldats est augmentée.
* **La Condition de Victoire :** La partie ne peut être remportée par la simple élimination répétée des Héros ennemis, ces derniers étant automatiquement ressuscités après un délai de 10 secondes. La victoire n'est obtenue que lorsque la totalité des camps de l'équipe adverse a été capturée ainsi que des bases d'apparition, ce qui prive leurs Héros de tout point de réapparition. Une fois les adversaires sans base, leur élimination est définitive.

### Mécaniques de Jeu et Combats

Le système de jeu distingue deux types d'actions offensives : le transfert de bataillons (soldats) et le déplacement physique d'un Héros. La résolution des conflits est basée sur la comparaison des forces sur le site. **un Héros possède une valeur de combat fixe de 1.5**, qu'il soit en position d'attaque ou de défense. Lorsqu'un camp est défendu par un Héros, cette valeur de 1.5 est additionnée au nombre de soldats présents pour déterminer la force de défense totale.

#### 1. Attaque par un bataillon de Soldats
* **Vers un camp allié (Renfort) :** Les soldats transférés sont simplement ajoutés à la garnison existante.
* **Vers un camp ennemi ou neutre :** Les forces sont comparées.
  * **Victoire de l'attaquant** : Le camp est capturé par l'attaquant. Le camp conquis est alors occupé par les soldats survivants (calculés par la différence : `Force Attaquant - Force Défenseur`). Si un Héros ennemi participait à la défense du camp, **celui-ci est tué lors de l'assaut**.
  * **Défaite ou Match Nul** : L'assaut est repoussé et le bataillon attaquant est entièrement anéanti. En contrepartie, des pertes équivalentes à la force de l'attaque sont infligées à la garnison de défense. Si les dégâts subis par la défense sont supérieurs au nombre de simples soldats, le Héros en défense peut également être tué.

#### 2. Attaque par le Héros (Déplacement)
* **Vers un camp allié :** Un déplacement pacifique est effectué, la position du Héros est simplement mise à jour.
* **Vers un camp ennemi ou neutre :** La force du Héros (1.5) est confrontée à la garnison adverse.
  * **Victoire du Héros** *(Force du Héros > Force Défenseur)* : La base est capturée par le Héros (possible uniquement si le camp est vide ou très faiblement défendu). Les soldats ennemis éventuels sont éliminés. Le camp conquis ne possède alors aucune garnison (0 soldat).
  * **Défaite du Héros** : L'assaut échoue et **le Héros attaquant est tué**. Avant de succomber, des pertes à hauteur de sa propre force de frappe (1.5) sont infligées à la garnison ennemie.

#### 3. Mort et Réapparition (Respawn)
* **Pénalité de mort :** Lorsqu'un Héros est tué (que ce soit lors d'une attaque ou d'une défense), il est temporairement retiré de la carte pour une durée de **10 secondes**.
* **Respawn :** À l'issue de ce délai, le Héros est automatiquement ressuscité sur un autre camp contrôlé par son équipe.
* **Élimination :** Si un Héros meurt et qu'**aucun camp de réapparition allié** n'est disponible pour son respawn (l'équipe ne contrôle plus aucun territoire), le joueur est éliminé de la partie.

## Caractéristiques principales

- **Contrôle distribué** : Algorithme de la file d'attente répartie pour synchroniser les 4 sites, utilisant des estampilles (Lamport)
- **Actions en temps réel** : Envoi de soldats, déplacement de héros, génération automatique, respawn, fin de jeu
- **Interface Web** : Dashboard WebSocket pour chaque joueur
- **Communication via Stdin/Stdout** : Propagation des mises à jour entre contrôleurs; et contrôleur et application
- **Snapshot** : Algorithme de calcul d'instantanné pour la prise de Snapshot. La vérification est gérée par l'implémentation d'horloges vectorielles
- **Diffusion** : Algorithme de Diffusion pour propager un message entre les différents sites
- **Élection** : Algorithme d'élection pour prévenir d'un conflit entre différentes demande réseau
- **Ajout/Suppression de joueur** : Possibilité d'ajouter et de supprimer des joueurs (sites) en temps réel
- **Gestion de panne** : En cas de Panne d'un site, la topologie s'adapte pour le supprimer

## Architecture

```
SR05_PROJET/
├── cmd/
│   ├── application/
│   │   └── main.go
│   ├── client/
│   │   └── static/
│   │       ├── script.js
│   │       ├── style.css
│   │       └── index.html
│   └── controleur/
│       └── main.go
├── etude/
│   ├── default_network.sh
│   ├── net
│   ├── net.go
│   ├── network.sh
│   └── test.sh
├── internal/
│   ├── constantes/
│   │   ├── carte.go
│   │   └── constante.go
│   ├── jeu/
│   │   ├── action/
│   │   │   ├── action.go
│   │   │   └── traiter.go
│   │   ├── etat/
│   │   │   └── etat.go
│   │   ├── modeles/
│   │   │   ├── camp.go
│   │   │   ├── joueur.go
│   │   │   └── maj.go
│   │   └── moteur.go
│   ├── types/
│   │   └── types.go
│   └── web/
│       └── server.go
├── pkg/
│   ├── affichage/
│   │   └── terminal.go
│   └── controleur/
│       ├── distribues/
│       │   ├── file.go
│       │   ├── snapshot.go
│       │   └── vecteur.go
│       ├── config.go
│       ├── message.go
│       └── orchestrateur.go
├── .gitignore
├── application
├── controleur
├── go.mod
├── go.sum
├── README.md
└── start.sh
```

## Installation

### Prérequis

- Go 1.21+
- Linux/WSL (le projet utilise des pipes POSIX)

### Dépendances

```bash
go get github.com/gorilla/websocket
```

### Build et Lancement

```bash
./start.sh
```

### Interface Web

Accédez à `http://localhost:PORT` pour voir le dashboard du joueur (ports : 8081-8084 (+X nouveau joueur)).

Organisation du client Web sous forme de page HTML CSS JS. 
Le javascript permet de récupérer les actions effectuées par l'utilisateur pour les encoder en action gérables par l'application. Il permet aussi de gérer l'affichage dynamique, ainsi que les messages de morts, de victoire et de défaite.

Récupération du début de partie et des actions effectués via des messages au format JSON via la websocket.
Envoie d'actions à l'application au format JSON via la websocket.

**Actions disponibles:**
- **EnvoyerSoldats** : Envoyer des soldats d'un camp à un camp voisin
- **DeplacerJoueur** : Déplacer le héros vers un camp voisin
- **GenererSoldats** : Génére automatiquement toutes les 5 secondes (nombre = camps possédés)
- **VerifierRespawn** : Verifie la possibilité de réappariton d'un joueur (automatiquement)
- **Snapshot** : Déclencher une sauvegarde de l'état global du jeu
- **Charger snapshot** : Restaurer une sauvegarde JSON et propager l'état chargé à tous les sites

## Réseau

Le fonctionnement du jeu repose sur une architecture réseau : web <-> application(moteur) <-> contrôleur <-> net. Ce schéma est répété 4 fois (1 fois par joueur) relié par les net formant un anneau avec un lien bidirectionnel direct entre chaque net et un script bash central.

Ci-dessous une représentation du réseau:

![schema du réseau](schema_reseau.png "Schema du Réseau")

## Synchronisation

### L'Horloge Logique de Lamport :
- Chaque site possède un simple compteur (un entier).
- À chaque événement interne, le compteur fait +1.
- À la réception d'un message d'un autre site, le site met à jour son horloge locale : Horloge = max(Horloge_Locale, Horloge_Reçue) + 1.
### L'Estampille:
Elle est représentée par un tuple : (Date, SiteID). Le SiteID sert en cas d'égalité parfaite. Si deux sites font une action exactement à la même milliseconde logique, le site avec l'ID le plus petit gagne la priorité. Cela empêche tout interblocage.

### Section Critique
1. **Demande SC** : L'application demande l'autorisation au contrôleur s'il veut réaliser une action
2. **Exécution** : Une fois autorisé, une seule action est exécutée localement
3. **Propagation** : L'action est encodée et envoyée aux autres sites
4. **Libération** : Après finSC, le contrôleur peut autoriser le site suivant

### Communication Inter-sites

**Websocket, Stdin-Stdout et Channel** :  
1. Traduction des actions du client envoyé par la websocket en messages transmis via des channels au moteur de jeu.
2.  Serialisation en format JSON et transmission au controleur via les entrées-sorties standards (Stdin & Stdout).
3. Reception par le contrôleur et traitement
4. Transmission de messages aux Net et à l'application via les entrées-sorties standards
5. Transmission des messages du Net vers les autres Net
6.  Traitement par l'application et actualisation du front-end (Websocket)

## Flux des Actions

### Types de Messages :

#### Message UI/Serveur-Application :
JSON pur echangé via Websocket qui traduit les actions utilisateur (interaction UI; action reçue).

**Navigateur -> Serveur via Websocket**

- requêtes de type ```ActionRequest``` contenant les clics du joueur en JSON :``` {"type": "EnvoyerSoldats", "campSourceID": 1, "campDestinationID": 2, "nombreSoldats": 10}```

**Serveur -> Navigateur via Websocket**

- Objet ```StateUpdate``` : JSON contenant l'état absolu de tous les camps (qui les possède, combien de soldats) et de tous les joueurs (vivants, morts, position), poussé très régulièrement pour rafraîchir l'écran.

**Serveur -> Moteur(Application) via channel**
- Objet ```ActionRequest```

**Moteur(Application) -> Serveur via channel**
- Objet ```StateUpdate```

#### Messages Application-Contrôleur :
Chaine de caractère pouvant contenir un JSON formaté envoyé/reçu par les entrées-sorties standards.

**types de messages Application -> Contrôleur :**

-   ```demandeSC``` : Le moteur veut faire une action, il demande la permission au réseau.

-   ```finSC``` : Le moteur a fini son action, il rend la permission.

-   ```snapshot``` : Le moteur demande de lancer une sauvegarde globale.

-   ```update:{JSON...}``` : Le moteur donne au contrôleur une **action** (ex: un déplacement) à diffuser au reste du réseau.

-   ```snapshotState:{JSON...}``` : Le moteur livre l'état actuel de sa carte (joueurs, camps) au contrôleur pour la sauvegarde.

-   ```loadSnapshot:{JSON...}``` : Le moteur demande de charger une sauvegarde précise.

**Action:**  
Objets JSON sérialisés (encapsulés dans le champ ```Donnees``` de la structure ```MiseAJour```, elle-même transportée dans le ```msg``` d'un message réseau ```UPDATE```).

\
Exemple de message :

```update:{"Type":"EnvoyerSoldats","Donnees":"eyJqX2lkIjox...="}```

\
**types de messages Contrôleur -> Application :**

-   ```debutSC``` : Le contrôleur autorise le moteur à exécuter son **action**.

-   ```snapshotStateRequest``` : Le contrôleur ordonne au moteur de geler son état et de lui envoyer l'état actuel (déclenche l'envoi de snapshotState:).

-   ```loadSnapshotState:{JSON...}``` : Le contrôleur ordonne au moteur d'écraser son état actuel avec la sauvegarde fournie.




#### Messages Contôleur-Contrôleur :

Chaîne de caractères structurée avec des paires clé/valeur séparées par des ```;``` et ```=``` .

-   Exemple : ```,=type=REQ;=hlg=42;=src=1```


        ,=type=UPDATE;=msg={"Type":"EnvoyerSoldats","Donnees":"eyJq..."};=hlg=42;=src=1...

**types de messages :**

-   ``` REQ, ACK, REL```  : Messages de l'algorithme de Lamport pour demander l'accès (REQ), accuser réception (``` ACK``` ) ou libérer (``` REL``` ) la Section Critique (``` SC``` ).

-   ``` UPDATE```  : Transporte une mise à jour de l'état du jeu (le message contient un champ msg avec du JSON imbriqué).

-   ``` SNAPSHOT_START, SNAPSHOT_ETAT, SNAPSHOT_PREPOST ``` : Messages pour initier une sauvegarde globale via un algorithme de calculs d'instantané, envoyer l'état d'un site, ou rattraper les messages prepost pendant la capture. La vérification de l'etat des snapshots repose sur l'utilisation d'Horloge Vectorielles.

- ``` LOAD_SNAPSHOT```  : Ordonne à tous les contrôleurs de distribuer un état sauvegardé.
- ``` SNAPSHOT_DONE``` : Prévient les autres controleurs que la snapshot est terminé et réinitialise leur "etat pour snapshot" 

#### Messages Contrôleur-Net :
Chaînes de caractères interceptées par `Net` depuis l'entrée standard ou relayées vers l'anneau.

**types de messages Contrôleur -> Net :**

-   `CTL:CHECK` : Réinitialise le compteur de timeout de surveillance prouvant que le contrôleur local est toujours en vie.
-   `CTL:DEMAJOUT` / `CTL:DEMSUPPR` : Déclenche le processus d'élection en se déclarant candidat et diffuse la demande d'ajout ou de suppression sur l'anneau.
-   `CTL:AJOUT` / `CTL:SUPPR` : Si `AJOUT` mise en place d'un flag d'ajout .Si `SUPPR`, envoie directement l'ordre de suppression au Shell. 
-   `CTL:SNAPSHOTDONE{fichier}` : Déclenche l'ajout effectif via le Shell (envoie `AJOUT`) une fois la capture de l'état global terminée.
-   `CTL:{Message}` : Convertit tout autre message applicatif distribué classique en `NET:{Message}` et l'injecte dans l'anneau réseau (ex: `REQ`, `ACK`, `UPDATE`).

**types de messages Net -> Contrôleur :**

-   `NET_CHECK` : Accusé de réception de vie renvoyé par le réseau, déclenche un `CHECK` en retour.
-   `NET_DEMAJOUTOK` / `NET_DEMSUPPROK` : Confirme que l'élection a été gagnée par ce site. Le contrôleur autorise l'application à poursuivre la procédure.
-   `NET_AJOUT_{id}` : Informe le contrôleur qu'un nouveau site a rejoint physiquement l'anneau.
-   `NET_SUPPRIMER_{id}` : Informe le contrôleur qu'un site a quitté l'anneau, pour mise à jour de la topologie locale.
-   `NET_INSER_{data}` : Transmet le fichier de snapshot global au contrôleur afin d'initialiser l'état du nouveau site entrant.
-   `{Message}` (sans préfixe) : Message distribué classique de l'algorithme d'exclusion mutuelle (transmis tel quel à l'orchestrateur).


#### Messages Net-Net :
Messages transitant de voisin en voisin (topologie en anneau TCP). Tout message préfixé par `NET:` est lu, traité si nécessaire, puis relayé au voisin suivant s'il n'a pas fini son tour.

**types de messages :**

-   `NET:CHECK` : Message de "heartbeat" relancé périodiquement pour maintenir la connexion active et réinitialiser les compteurs de panne du voisin.
-   `NET:DEMCHANGE_{id}` : Message de l'algorithme d'élection (le plus petit ID gagne) pour obtenir l'exclusivité d'ajouter ou de supprimer un nœud.
-   `NET:AJOUT_{newID}_{srcID}` : Notification réseau de l'ajout d'un nouveau site. Parcourt l'anneau jusqu'à revenir à l'émetteur (`srcID`).
-   `NET:SUPPRIMER_{delID}_{srcID}` : Notification réseau de la suppression d'un site.
-   `NET:INSER_{data}_{srcID}` : Propagation de l'état de jeu de base (données du snapshot) nécessaire à la synchronisation du nouveau joueur.
-   `NET:type=...` : Messages distribués de l'algorithme d'exclusion mutuelle (`REQ`, `ACK`, `REL`, `UPDATE`, etc.). Relégués sans altération.


#### Messages Net-Shell :
`Net` écrit des commandes dans un tube nommé Unix (`/tmp/pipe_controle_reseau`) et écoute les réponses sur l'entrée standard pour manipuler la topologie.

**types de messages Net -> Shell :**

-   `AJOUT {id} {id}` : L'élection est gagnée et le snapshot est prêt, commande au script shell de creer les tubes nommés et de lancer le nouveau site en le connectant.
-   `SUPPRIMER {id} {id}` : Commande la fermeture volontaire d'un site.
-   `SUPPRIMER {id} -1` : Détection de panne réseau. Le timeout du voisin (`missedChecksNET`) a été atteint, le shell doit purger le processus.

**types de messages Shell -> Net :**

-   `SHELL:AJOUT_{id}_OK` : L'ajout physique a réussi. `Net` notifie l'anneau et le contrôleur, puis libère la Section Critique.
-   `SHELL:SUPPRIMER_{id}_OK` : La suppression a réussi. `Net` notifie l'anneau et libère la Section Critique.
-   `SHELL:{action}_ERREUR` : Échec de l'opération système (port occupé, erreur d'exécution). `Net` annule les processus d'ajout/suppression en cours et force une `finSC` pour éviter tout interblocage.


## Sauvegarde répartie par instantané

Il y a une fonctionnalité de sauvegarde répartie permettant de capturer une configuration globale  du jeu.
On se base alors sur l'algorithme "Instantané avec reconstitution de configuration, version finale, site Si" du cours.


L'objectif est de produire un fichier JSON contenant :

- l'état local de chaque site
- l'état courant du jeu connu par chaque application
- l'état de la file répartie du contrôleur
- les messages prépost nécessaires à la reconstitution
- une date vectorielle pour chaque état local
- un indicateur de cohérence vectorielle (pour vérifier si le snapshot est cohérent par rapport aux horloges vectorielles ou bien s'il y a un problème)

### Principe général

Chaque site a une couleur:

- **blanc** : le site n'a pas encore pris son instantané
- **rouge** : le site a déjà sauvegardé son état local

Lorsqu'un site déclenche un snapshot depuis l'interface web, il devient l'**initiateur**. Il passe en rouge, sauvegarde son état local, puis diffuse le démarrage du snapshot aux autres sites.

Chaque site qui reçoit la demande de démarrage du snapshot capture à son tour :

- son identifiant de site
- son estampille
- sa file répartie
- son horloge vectorielle
- l'état local du jeu en JSON

Les états (locaux) sont ensuite envoyés vers l'initiateur, qui les mixe pour construire la sauvegarde globale.

### Gestion des messages en transit

Pendant le snapshot, les messages de l'appli continuent de circuler. 
Pour ne pas produire une sauvegarde incohérente, les messages sont colorés avec la couleur du site émetteur.

Deux cas :

1. Un site blanc reçoit un message rouge :  
   il comprend qu'un snapshot est en cours, passe en rouge et capture immédiatement son état local.

2. Un site rouge reçoit un message blanc :  
   le message a été envoyé avant le snapshot mais reçu après la prise d'état local. C'EST UN MESSAGE **prépost**, qui sera transmis à l'initiateur.

Ces messages prépost permettent de représenter les messages en transit au moment de la sauvegarde.

### Bilan des messages

Chaque site a également un bilan local : c'est le nombre de messages de l'appli émis moins le nombre de messages de l'appli reçus.

L'initiateur utilise les bilans/snapshots reçus avec les états locaux pour savoir combien de messages prépost doivent encore être collectés. Le snapshot est terminé lorsque :
- tous les états locaux attendus sont reçus 
- tous les messages prépost attendus sont reçus


Le site initiateur écrit alors un fichier JSON de sauvegarde.

### "Dates" avec les horloges vectorielles

Chaque contrôleur a une horloge vectorielle. Elle est mise à jour lors des émissions et réceptions de messages.

Lorsqu'un site prend son instantané, son horloge vectorielle est copiée dans son état local. 
La sauvegarde globale contient donc une horloge vectorielle par site.
qui ressemble à "vecteur": { "0": 21, "1": 21, "2": 18, "3": 20 }

### Vérification de cohérence

La cohérence de la sauvegarde est vérifiée grâce aux horloges vectorielles.

Pour chaque paire de sites `i` et `j`, on vérifie si Vj[i] <= Vi[i]
Cela veut dire qu'il y a pas 

On crée alors le champ  "coherent_vectoriel": true dans le fichier JSON.

### Chargement d'une sauvegarde/snapshot

Un snapshot peut être chargé depuis l'interface web, en sélectionnant un `snapshot_*.json`

Le chargement utilise le champ `etat_jeu` qui correspond à l'état du jeu au moment du snapshot : camps, joueurs, soldats, positions et vie/mort des joueurs.

Le chargement suit le déroulement suivant :

1. On sélectionne fichier JSON de snapshot dans l'interface web.
2. L'application extrait un état de jeu sauvegardé depuis `etats_locaux`.
3. Cet état est envoyé au contrôleur local avec une action de chargement.
4. Le contrôleur applique l'état localement puis diffuse un message `LOAD_SNAPSHOT` aux autres contrôleurs.
5. Chaque contrôleur transmet l'état restauré à son moteur de jeu local.
6. Chaque moteur remplace son état courant par l'état chargé et pousse la nouvelle configuration aux clients web.

### Algorithmes de Gestion Réseau (Module Net)

La gestion de l'architecture distribuée repose sur le module `Net`, qui maintient la topologie dynamique grâce à deux mécanismes : la diffusion en anneau et un algorithme d'élection.

#### Diffusion dans l'Anneau
Étant donné la structure en anneau de la topologie réseau, le routage des messages suit un principe de diffusion stricte. Dans la pratique, un nœud (processus `Net`) relaie systématiquement les messages qu'il reçoit à son unique successeur (sa sortie étant reliée à l'entrée de ce dernier). Un message effectue ainsi un tour complet de l'anneau en passant par chaque site, jusqu'à revenir à son site initiateur qui se charge alors de le détruire pour éviter les boucles infinies.

#### Élection (Ajout et Suppression de Nœuds)
Pour garantir la cohérence lors d'une modification de la topologie (ajout ou suppression d'un joueur en cours de partie), le réseau s'assure qu'un seul site à la fois obtient le droit de modifier l'anneau. Le module `Net` participe donc à un algorithme d'élection par diffusion.

Le déroulement se fait en plusieurs étapes :
1. **Déclenchement :** Lorsqu'un événement d'ajout ou de suppression est requis par l'Orchestrateur (via `CTL:DEMAJOUT` ou `CTL:DEMSUPPR`), le nœud modifie son état interne pour devenir `Candidat`.
2. **Diffusion :** Le nœud diffuse un message `NET:DEMCHANGE_{id}` dans l'anneau.
3. **Propagation :** Chaque nœud recevant ce message ajoute le candidat à sa mémoire locale (`listeCandidats`) avant de relayer le message à son successeur.
4. **Résolution :** Quand le message original revient à son émetteur (tour complet), la phase de candidature est close. Le nœud candidat comparant la liste détermine le vainqueur : le nœud possédant l'**ID minimal** devient `Elu`, tandis que tous les autres deviennent `Perdu`.

Le cycle de vie d'une élection au sein d'un nœud traverse donc les états suivants : `NonDefini` ➔ `Candidat` ➔ `Elu` ou `Perdu` ➔ `NonDefini`.

### Reconfiguration Dynamique de l'Anneau (Script Shell)

Le script de lancement agit comme un routeur/administrateur réseau. Il écoute en continu les directives émises par les modules `Net` via le tube nommé de contrôle (`/tmp/pipe_controle_reseau`) pour manipuler physiquement les processus et recâbler l'anneau en temps réel à l'aide de tubes nommés (pipes POSIX).

#### 1. Procédure d'Ajout (`AJOUT`)
Lorsqu'un nœud (la Source) a obtenu l'autorisation d'ajouter un nouveau joueur, le Shell exécute les actions suivantes :
* Génération des nouveaux tubes nommés (entrées/sorties pour `application`, `controleur` et `net`) pour le futur site.
* Le Shell identifie le processus de communication (`cat`/`tee`) qui connecte la Source à son Fils actuel et le suspend.
* Démarrage des trois nouveaux processus locaux (`application`, `controleur`, `net`).
* Le nouveau site est intercalé dans l'anneau. Le flux de données est redirigé pour former le chemin : `Source ➔ Nouveau Site ➔ Ancien Fils`.
* Envoi du signal `SHELL:AJOUT_{id}_OK` au nœud source.

#### 2. Procédure de Suppression (`SUPPRIMER`)
Lorsqu'un nœud doit être retiré (départ volontaire ou panne réseau détectée via timeout), le Shell détruit le site :
* Localisation du site Cible à supprimer, ainsi que de son Parent et de son Fils direct. En cas de panne (identifiant `-1`), la cible devient automatiquement le parent du nœud ayant signalé la perte de connexion.
* Arrêt forcé (`kill -HUP`) des processus `net`, `controleur` et `application` de la cible, ainsi que de tous ses sous-processus de routage orphelins.
* L'anneau est refermé en connectant directement la sortie du Parent à l'entrée du Fils (`Parent ➔ Fils`).
* Suppression des tubes de la cible (`\rm -f`) et envoi du signal `SHELL:SUPPRIMER_{id}_OK`.

## Debugging

Les logs colorisés sont affichés avec le préfixe `[MODULE]` :
- `+ ` : Information
- `✓ ` : Succès
- `! ` : Warning
- `✗ ` : Erreur

## Auteurs
* Cariou Baptiste
* Perdereau Tom
* Charlène Jiang 
* D'Alessio Leonardoken