# SR05 - Jeu Stratégique Distribué

Un jeu stratégique multi-joueurs en temps réel avec synchronisation distribuée utilisant un algorithme de section critique pour garantir la cohérence d'état entre plusieurs nœuds.

## Description

Ce projet implémente un jeu de stratégie où les joueurs contrôlent des camps et des armées. Le système est distribué sur plusieurs sites, avec une synchronisation garantie via un contrôleur distribué gérant les sections critiques. Les actions des joueurs sont coordonnées pour maintenir la cohérence de l'état du jeu.

### Caractéristiques principales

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

## Mécanique du Jeu

### Combats

- **Attaque alliée** : Les soldats se fusionnent simplement
- **Attaque ennemie** : Comparaison des forces
  - Victoire : Forces attaquant > Forces défenseur + 1 (le héros meurt)
  - Défaite : Le héros attaquant meurt, respawn dans 10s
  - Défense : Les défenseurs survivent

### Respawn

- Après la mort, respawn automatique au bout de 10 secondes
- Si pas de camp allié disponible : élimination définitive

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

🚀 En développement - Génération automatique de soldats et propagation réseau implémentées



## Getting started

To make it easy for you to get started with GitLab, here's a list of recommended next steps.

Already a pro? Just edit this README.md and make it your own. Want to make it easy? [Use the template at the bottom](#editing-this-readme)!

## Add your files

* [Create](https://docs.gitlab.com/user/project/repository/web_editor/#create-a-file) or [upload](https://docs.gitlab.com/user/project/repository/web_editor/#upload-a-file) files
* [Add files using the command line](https://docs.gitlab.com/topics/git/add_files/#add-files-to-a-git-repository) or push an existing Git repository with the following command:

```
cd existing_repo
git remote add origin https://gitlab.utc.fr/sr05_projet/sr05_projet.git
git branch -M main
git push -uf origin main
```

## Integrate with your tools

* [Set up project integrations](https://gitlab.utc.fr/sr05_projet/sr05_projet/-/settings/integrations)

## Collaborate with your team

* [Invite team members and collaborators](https://docs.gitlab.com/user/project/members/)
* [Create a new merge request](https://docs.gitlab.com/user/project/merge_requests/creating_merge_requests/)
* [Automatically close issues from merge requests](https://docs.gitlab.com/user/project/issues/managing_issues/#closing-issues-automatically)
* [Enable merge request approvals](https://docs.gitlab.com/user/project/merge_requests/approvals/)
* [Set auto-merge](https://docs.gitlab.com/user/project/merge_requests/auto_merge/)

## Test and Deploy

Use the built-in continuous integration in GitLab.

* [Get started with GitLab CI/CD](https://docs.gitlab.com/ci/quick_start/)
* [Analyze your code for known vulnerabilities with Static Application Security Testing (SAST)](https://docs.gitlab.com/user/application_security/sast/)
* [Deploy to Kubernetes, Amazon EC2, or Amazon ECS using Auto Deploy](https://docs.gitlab.com/topics/autodevops/requirements/)
* [Use pull-based deployments for improved Kubernetes management](https://docs.gitlab.com/user/clusters/agent/)
* [Set up protected environments](https://docs.gitlab.com/ci/environments/protected_environments/)

***

# Editing this README

When you're ready to make this README your own, just edit this file and use the handy template below (or feel free to structure it however you want - this is just a starting point!). Thanks to [makeareadme.com](https://www.makeareadme.com/) for this template.

## Suggestions for a good README

Every project is different, so consider which of these sections apply to yours. The sections used in the template are suggestions for most open source projects. Also keep in mind that while a README can be too long and detailed, too long is better than too short. If you think your README is too long, consider utilizing another form of documentation rather than cutting out information.

## Name
Choose a self-explaining name for your project.

## Description
Let people know what your project can do specifically. Provide context and add a link to any reference visitors might be unfamiliar with. A list of Features or a Background subsection can also be added here. If there are alternatives to your project, this is a good place to list differentiating factors.

## Badges
On some READMEs, you may see small images that convey metadata, such as whether or not all the tests are passing for the project. You can use Shields to add some to your README. Many services also have instructions for adding a badge.

## Visuals
Depending on what you are making, it can be a good idea to include screenshots or even a video (you'll frequently see GIFs rather than actual videos). Tools like ttygif can help, but check out Asciinema for a more sophisticated method.

## Installation
Within a particular ecosystem, there may be a common way of installing things, such as using Yarn, NuGet, or Homebrew. However, consider the possibility that whoever is reading your README is a novice and would like more guidance. Listing specific steps helps remove ambiguity and gets people to using your project as quickly as possible. If it only runs in a specific context like a particular programming language version or operating system or has dependencies that have to be installed manually, also add a Requirements subsection.

## Usage
Use examples liberally, and show the expected output if you can. It's helpful to have inline the smallest example of usage that you can demonstrate, while providing links to more sophisticated examples if they are too long to reasonably include in the README.

## Support
Tell people where they can go to for help. It can be any combination of an issue tracker, a chat room, an email address, etc.

## Roadmap
If you have ideas for releases in the future, it is a good idea to list them in the README.

## Contributing
State if you are open to contributions and what your requirements are for accepting them.

For people who want to make changes to your project, it's helpful to have some documentation on how to get started. Perhaps there is a script that they should run or some environment variables that they need to set. Make these steps explicit. These instructions could also be useful to your future self.

You can also document commands to lint the code or run tests. These steps help to ensure high code quality and reduce the likelihood that the changes inadvertently break something. Having instructions for running tests is especially helpful if it requires external setup, such as starting a Selenium server for testing in a browser.

## Authors and acknowledgment
Show your appreciation to those who have contributed to the project.

## License
For open source projects, say how it is licensed.

## Project status
If you have run out of energy or time for your project, put a note at the top of the README saying that development has slowed down or stopped completely. Someone may choose to fork your project or volunteer to step in as a maintainer or owner, allowing your project to keep going. You can also make an explicit request for maintainers.
