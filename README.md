# SR05 - Jeu Stratégique Distribué

Un jeu stratégique multi-joueurs en temps réel avec synchronisation distribuée utilisant un algorithme de section critique pour garantir la cohérence d'état entre plusieurs nœuds.

## Description

Ce projet implémente un jeu de stratégie où les joueurs contrôlent des camps et des armées. Le système est distribué sur plusieurs sites, avec une synchronisation garantie via un contrôleur distribué gérant les sections critiques. Les actions des joueurs sont coordonnées pour maintenir la cohérence de l'état du jeu.

## 🎯 But du Jeu

Ce jeu de stratégie en temps réel (RTS) disputé en équipe (**2 contre 2**) a pour objectif final: la **domination totale** de la carte et l'**élimination définitive** de l'équipe adverse.

* **Les Alliances :** Les 4 joueurs sont répartis en deux factions rivales : l'équipe **Bleue** (Joueurs 1 et 2) et l'équipe **Rouge** (Joueurs 3 et 4). Une coopération entre alliés doit être mise en place afin que les attaques et les défenses soient parfaitement coordonnées.
* **Le Contrôle du Territoire :** L'économie du jeu est basée sur la conquête. L'influence de chaque équipe doit être étendue par la capture de camps neutres ou ennemis. Plus le nombre de camps contrôlés est grand, plus la capacité de production passive de soldats est augmentée.
* **La Condition de Victoire :** La partie ne peut être remportée par la simple élimination répétée des Héros ennemis, ces derniers étant automatiquement ressuscités après un délai de 10 secondes. La victoire n'est obtenue que lorsque la totalité des camps de l'équipe adverse a été capturée ainsi que des bases d'apparition, ce qui prive leurs Héros de tout point de réapparition. Une fois les adversaires sans base, leur élimination est définitive.

### ⚔️ Mécaniques de Jeu et Combats

Le système de jeu distingue deux types d'actions offensives : le transfert de bataillons (soldats) et le déplacement physique d'un Héros. La résolution des conflits est basée sur la comparaison des forces sur le site. **Il est à noter qu'un Héros possède une valeur de combat fixe de 1.5**, qu'il soit en position d'attaque ou de défense. Lorsqu'un camp est défendu par un Héros, cette valeur de 1.5 est additionnée au nombre de soldats présents pour déterminer la force de défense totale.

#### 1. Attaque par un bataillon de Soldats
* **Vers un camp allié (Renfort) :** Les soldats transférés sont simplement ajoutés à la garnison existante.
* **Vers un camp ennemi ou neutre :** Les forces sont comparées.
  * **Victoire de l'attaquant** *(Force Attaquant > Force Défenseur + 1)* : Le camp est capturé par l'attaquant. Le camp conquis est alors occupé par les soldats survivants (calculés par la différence : `Force Attaquant - Force Défenseur`). Si un Héros ennemi participait à la défense du camp, **celui-ci est tué lors de l'assaut**.
  * **Défaite ou Match Nul** : L'assaut est repoussé et le bataillon attaquant est entièrement anéanti. En contrepartie, des pertes équivalentes à la force de l'attaque sont infligées à la garnison de défense. Si les dégâts subis par la défense sont supérieurs au nombre de simples soldats, le Héros en défense peut également être tué.

#### 2. Attaque par le Héros (Déplacement)
* **Vers un camp allié :** Un déplacement pacifique est effectué, la position du Héros est simplement mise à jour.
* **Vers un camp ennemi ou neutre :** La force du Héros (1.5) est confrontée à la garnison adverse.
  * **Victoire du Héros** *(Force du Héros > Force Défenseur)* : La base est capturée par le Héros (possible uniquement si le camp est vide ou très faiblement défendu). Les soldats ennemis éventuels sont éliminés. Le camp conquis ne possède alors aucune garnison (0 soldat).
  * **Défaite du Héros** : L'assaut échoue et **le Héros attaquant est tué**. Avant de succomber, des pertes à hauteur de sa propre force de frappe (1.5) sont infligées à la garnison ennemie.

#### 3. Mort et Réapparition (Respawn)
* **Pénalité de mort :** Lorsqu'un Héros est tué (que ce soit lors d'une attaque ou d'une défense), il est temporairement retiré de la carte pour une durée de **10 secondes**.
* **Respawn :** À l'issue de ce délai, le Héros est automatiquement ressuscité sur un autre camp contrôlé par son équipe.
* **💀 Élimination définitive :** Si un Héros meurt et qu'**aucun camp de réapparition allié** n'est disponible pour son respawn (l'équipe ne contrôle plus aucun territoire), le joueur est définitivement éliminé de la partie.

## Caractéristiques principales

- **Contrôle distribué** : Algorithme de section critique pour synchroniser les 4 sites
- **Actions en temps réel** : Envoi de soldats, déplacement de héros, génération automatique
- **Interface Web** : Dashboard WebSocket pour chaque joueur avec synchronisation automatique
- **Communication TCP** : Propagation des mises à jour entre pairs
- **Génération automatique** : Les soldats se génèrent automatiquement (quantité = nombre de camps possédés par l'équipe)

## Architecture

```
cmd/
├── controleur/       # Orchestrateur de section critique (0-based)
├── entree_jeu/       # Point d'entrée initial
└── web/              # Serveur web avec WebSocket (1-based)

internal/
├── jeu/
│   ├── action/       # Logique des actions (EnvoyerSoldats, DeplacerJoueur, GenererSoldats)
│   ├── etat/         # État global du jeu
│   └── modeles/      # Entités (Camp, Joueur, MiseAJour)
├── constantes/       # Configuration initiale des camps et joueurs
└── affichage/        # Logging colorisé

pkg/
├── affichage/        # Utilities de display
└── controleur/       # Interfaces de communication avec le contrôleur distribué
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
./launch.sh
```

### Interface Web

Accédez à `http://localhost:PORT` pour voir le dashboard du joueur.

**Actions disponibles:**
- **EnvoyerSoldats** : Envoyer des soldats d'un camp à un camp voisin
- **DeplacerJoueur** : Déplacer le héros vers un camp voisin
- **GenererSoldats** : Généré automatiquement toutes les 5 secondes (nombre = camps possédés)

## Architecture de Synchronisation

### Section Critique (SC)

1. **Demande SC** : Le serveur demande l'autorisation au contrôleur
2. **Exécution** : Une fois autorisé, une seule action est exécutée localement
3. **Propagation** : L'action est encodée et envoyée aux autres sites
4. **Libération** : Après finSC, le contrôleur peut autoriser le site suivant

### Communication Inter-sites

- **Ports TCP** : 9001-9004 (un par site)
- **Format** : Messages sérialisés en JSON avec URL encoding
- **Synchronisation WebSocket** : Les mises à jour d'état sont notifiées une fois par SC validée

## Flux des Actions

```
Client WebSocket
    ↓
handleActionFromClient → actionReqChan
    ↓
processActions (goroutine unique)
    ├─ Demande SC au contrôleur
    ├─ Exécution locale
    ├─ Broadcast aux peers
    └─ pushState → Tous les clients WebSocket
```

## Notes d'Implémentation

- **Séquentialité** : Les actions passent par un canal unique (`actionReqChan`) avant d'accéder à la SC
- **Conversion d'IDs** : 0-based pour le contrôleur, 1-based pour le réseau
- **Génération automatique** : S'exécute toutes les 5 secondes pour chaque joueur en parallèle
- **Broadcast** : Les mises à jour sont propagées aux autres sites via TCP

## Développement

### Structure d'Action

Pour ajouter une nouvelle action, implémenter l'interface `Action`:

```go
type Action interface {
    EstValide(etat *etat.EtatJeu) bool
    CreerMiseAJour() md.MiseAJour
    Executer(etat *etat.EtatJeu)
}
```

### Debugging

Les logs colorisés sont affichés avec le préfixe `[MODULE]` :
- `+ ` : Information
- `✓ ` : Succès
- `! ` : Warning
- `✗ ` : Erreur

## Statut

🚀 En développement - Système de réapparition des héros
🚀 En développement - Fin de jeu 




## License
For open source projects, say how it is licensed.

## Project status
If you have run out of energy or time for your project, put a note at the top of the README saying that development has slowed down or stopped completely. Someone may choose to fork your project or volunteer to step in as a maintainer or owner, allowing your project to keep going. You can also make an explicit request for maintainers.
