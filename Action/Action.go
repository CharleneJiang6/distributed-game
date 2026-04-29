package Action

import (
	"encoding/json"
	constante "sr05_projet/Constante"
	etat "sr05_projet/Etat"

	"fmt"
	md "sr05_projet/Modele"
	"time"
)

type Action interface {
	EstValide(etat *etat.EtatJeu) bool
	CreerMiseAJour() md.MiseAJour //Creer un Message d'action
	Executer(etat *etat.EtatJeu)  //Exécuter l'action sur l'état du jeu
}

type ActionEnvoyerSoldats struct {
	JoueurID          int     `json:"j_id"`
	CampSourceID      int     `json:"src"`
	CampDestinationID int     `json:"dst"`
	NombreSoldats     float64 `json:"qty"`
}

func (a *ActionEnvoyerSoldats) EstValide(etat *etat.EtatJeu) bool {

	// Vérifier que le joueur existe
	joueur := etat.GetJoueurById(a.JoueurID)
	if joueur == nil || joueur.GetEstVivant() != constante.VIVANT || joueur.GetEstElimine() == constante.ELIMINE {
		return false
	}
	// Vérifier que les camps source et destination existent
	campSource := etat.GetCampById(a.CampSourceID)
	campDestination := etat.GetCampById(a.CampDestinationID)
	if campSource == nil || campDestination == nil {
		return false
	}

	// Vérifier que le joueur est propriétaire du camp source
	if campSource.GetProprietaireId() != a.JoueurID || joueur.GetCampActuelId() != a.CampSourceID {
		return false
	}
	// Vérifier que le camp source et le camp destination sont voisins
	if !campSource.EstVoisin(a.CampDestinationID) {
		return false
	}

	// Vérifier que le nombre de soldats à envoyer est positif et ne dépasse pas le nombre de soldats disponibles dans le camp source
	if a.NombreSoldats <= 0 || int(a.NombreSoldats) > campSource.GetNbSoldats() {
		return false
	}
	return true

}

func (a *ActionEnvoyerSoldats) CreerMiseAJour() md.MiseAJour {
	// On sérialise l'objet complet en JSON
	donnees, _ := json.Marshal(a)
	return md.MiseAJour{
		Type:    "EnvoyerSoldats",
		Donnees: donnees,
	}
}
func (a *ActionEnvoyerSoldats) Executer(etat *etat.EtatJeu) {
	campSource := etat.GetCampById(a.CampSourceID)
	campDestination := etat.GetCampById(a.CampDestinationID)
	nbSoldats := int(a.NombreSoldats)
	joueurAttaquant := etat.GetJoueurById(a.JoueurID)
	if joueurAttaquant == nil || campSource == nil || campDestination == nil {
			return
		}
	
	if joueurAttaquant.GetEstVivant() != constante.VIVANT || campSource.GetProprietaireId() != a.JoueurID || campSource.GetNbSoldats() < nbSoldats {
		// L'action n'est plus valide au moment de l'exécution (ex: le joueur a été tué entre temps, ou les soldats ont été utilisés dans une autre action)
		fmt.Printf("[DEBUG] Action EnvoyerSoldats annulée : Incohérence (mort, perte du camp ou manque de soldats) pour le joueur %d\n", a.JoueurID)
		return
	}
		

	//On retire les soldats du camp source
	campSource.RetirerSoldats(nbSoldats)
	proprioCibleID := campDestination.GetProprietaireId()
	estAllie := false
	if proprioCibleID == a.JoueurID {
		// Si le camp destination appartient déjà au joueur
		estAllie = true
	} else if proprioCibleID != -1 {
		// Si le camp destination appartient à un autre joueur, vérifier s'ils sont dans la même équipe
		joueurDefenseur := etat.GetJoueurById(proprioCibleID)
		if joueurDefenseur != nil && joueurAttaquant.GetEquipeId() == joueurDefenseur.GetEquipeId() {
			estAllie = true //camp destination est allié
		}

	}
	if estAllie {
		// Si le camp destination est allié, on ajoute simplement les soldats
		campDestination.AjouterSoldats(nbSoldats)
	} else {
		// Si le camp destination est ennemi ou neutre, on effectue une attaque
		forceAttaquant := nbSoldats
		forceDefenseur := campDestination.GetNbSoldats()
		if forceAttaquant > forceDefenseur+1 {
			// L'attaquant gagne, prend le contrôle du camp et perd des soldats
			campDestination.SetProprietaireId(a.JoueurID)
			campDestination.SetNbSoldats(forceAttaquant - forceDefenseur)
		} else {
			// Le défenseur gagne ou l'égalité est atteint, le défenseur perd des soldats mais conserve le camp
			campDestination.SetNbSoldats(forceDefenseur - forceAttaquant)
		}

	}
}

type ActionDeplacerJoueur struct {
	JoueurID          int `json:"j_id"`
	CampSourceID      int `json:"src"`
	CampDestinationID int `json:"dst"`
}

func (a *ActionDeplacerJoueur) EstValide(etat *etat.EtatJeu) bool {

	// Vérifier que le joueur existe
	joueur := etat.GetJoueurById(a.JoueurID)
	if joueur == nil || joueur.GetEstVivant() != constante.VIVANT || joueur.GetEstElimine() == constante.ELIMINE {
		return false
	}

	// Vérifier que les camps source et destination existent
	campSource := etat.GetCampById(a.CampSourceID)
	campDestination := etat.GetCampById(a.CampDestinationID)
	if campSource == nil || campDestination == nil {
		return false
	}
	// Vérifier que le joueur se trouve bien dans ce camp
	if joueur.GetCampActuelId() != a.CampSourceID {
		return false
	}
	// Vérifier que le camp source et le camp destination sont voisins
	if !campSource.EstVoisin(a.CampDestinationID) {
		return false
	}
	proprioSourceID := campSource.GetProprietaireId()
	if proprioSourceID != a.JoueurID {
		// Le camp n'est pas possédé par le joueur, vérifier s'il est allié
		if proprioSourceID == -1 {
			return false // Un héros seul ne peut pas être sur un camp neutre sans le posséder
		}

		joueurProprio := etat.GetJoueurById(proprioSourceID)
		// Si le propriétaire n'est pas de mon équipe, je n'ai rien à faire ici
		if joueurProprio == nil || joueurProprio.GetEquipeId() != joueur.GetEquipeId() {
			return false
		}
	}
	// Vérifier que le camp source et le camp destination sont voisins
	if !campSource.EstVoisin(a.CampDestinationID) {
		return false
	}

	return true

}

func (a *ActionDeplacerJoueur) CreerMiseAJour() md.MiseAJour {
	// Créer une mise à jour pour l'action de déplacer un joueur
	donnees, _ := json.Marshal(a) // Sérialiser l'action en JSON
	return md.MiseAJour{
		Type:    "DeplacerJoueur",
		Donnees: donnees,
	}
}

func (a *ActionDeplacerJoueur) Executer(etat *etat.EtatJeu) {
	joueurAttaquant := etat.GetJoueurById(a.JoueurID)
	campDestination := etat.GetCampById(a.CampDestinationID)

	if joueurAttaquant == nil || campDestination == nil {
		return
	}

	if joueurAttaquant.GetEstVivant() != constante.VIVANT || joueurAttaquant.GetCampActuelId() != a.CampSourceID {
		fmt.Printf("[DEBUG] Déplacement annulé : Le joueur %d est mort ou n'est plus sur le camp source %d\n", a.JoueurID, a.CampSourceID)
		return
	}
	//Vérification de camp allié ou ennemi
	proprioCibleID := campDestination.GetProprietaireId()
	joueurDefenseur := etat.GetJoueurById(proprioCibleID)
	estAllie := false

	if proprioCibleID == a.JoueurID {
		estAllie = true
	} else if proprioCibleID != -1 {
		if joueurDefenseur != nil && joueurAttaquant.GetEquipeId() == joueurDefenseur.GetEquipeId() {
			estAllie = true
		}
	}

	//Déplacement
	if estAllie {
		// Le joueur se déplace dans un camp allié
		joueurAttaquant.SetCampActuelId(a.CampDestinationID)

	} else {
		// Le joueur attaque un camp ennemi ou neutre, on compare les forces
		forceAttaquant := joueurAttaquant.GetValeurHero()
		forceDefenseur := float64(campDestination.GetNbSoldats())

		// On vérifie s'il y a un héros ennemi dans cette base
		for _, j := range etat.Joueurs {
			if j.GetCampActuelId() == a.CampDestinationID && j.GetEquipeId() != joueurAttaquant.GetEquipeId() {
				forceDefenseur += j.GetValeurHero()
				break
			}
		}

		// Résolution du combat
		if forceAttaquant > forceDefenseur {
			// VICTOIRE : La base était vide (ou neutre sans défense)
			campDestination.SetProprietaireId(a.JoueurID)
			campDestination.SetNbSoldats(0) // Le héros occupe la base, mais 0 soldat "anonyme"
			joueurAttaquant.SetCampActuelId(a.CampDestinationID)

		} else {
			// DÉFAITE : LE HÉROS MEURT

			// Le joueur tue 1 soldat avant de mourir lui même
			restant := forceDefenseur - forceAttaquant
			survivantsDef := 0
			if restant > 0 {
				survivantsDef = int(restant + 0.5) // Arrondi au supérieur
			}
			campDestination.SetNbSoldats(survivantsDef)

			// Le héros meurt et est retiré du camp
			// Le joueur est téléporté à sa base d'origine
			fmt.Println("Mort du héros ! Recherche d'un point de respawn...")
			nouveauCamp := etat.TrouverCampDeRespawn(joueurAttaquant.GetId())
			if nouveauCamp == -1 {
				//Elimination du joueur : plus aucune base alliée disponible pour le respawn
				joueurAttaquant.SetEstElimine(constante.ELIMINE)
				joueurAttaquant.SetCampActuelId(-1) // Le joueur n'est plus sur la carte
				fmt.Printf("\n💀 JOUEUR %d ÉLIMINÉ : Plus aucune base alliée disponible !\n", a.JoueurID)
			} else {
				// Mort temporaire du joueur, avec respawn après un délai
				joueurAttaquant.SetEstVivant(constante.MORT)
				// On définit la résurrection dans 10 secondes par exemple
				joueurAttaquant.SetTimerRespawn(time.Now().Unix() + 10)
				// On le place virtuellement sur son futur camp de respawn (mais il est invisible/inactif)
				joueurAttaquant.SetCampActuelId(nouveauCamp)
				fmt.Printf("\n⏳ Joueur %d est mort. Respawn au Camp %d dans 10s...\n", a.JoueurID, nouveauCamp)
			}
		}
	}
}

type ActionGenererSoldats struct {
	JoueurID int `json:"j_id"`
	CampID   int `json:"camp_id"`
	Quantite int `json:"qty"`
}

func (a *ActionGenererSoldats) EstValide(etat *etat.EtatJeu) bool {
	camp := etat.GetCampById(a.CampID)
	// Vérifier que le camp existe et appartient toujours au joueur
	if camp != nil && camp.GetProprietaireId() == a.JoueurID {
		return true
	}
	return false
}

func (a *ActionGenererSoldats) CreerMiseAJour() md.MiseAJour {
	donnees, _ := json.Marshal(a)
	return md.MiseAJour{
		Type:    "GenererSoldats",
		Donnees: donnees,
	}
}

func (a *ActionGenererSoldats) Executer(etat *etat.EtatJeu) {
	camp := etat.GetCampById(a.CampID)
	// Vérifier que le camp existe et appartient toujours au joueur
	if camp != nil && camp.GetProprietaireId() == a.JoueurID {

		// Le camp est toujours au joueur, on peut générer les soldats
		camp.AjouterSoldats(a.Quantite)

	} else {
		// Le camp a été capturé entre la création de l'action et son exécution; on ne fait rien
		fmt.Printf("[DEBUG] Spawn annulé : Le camp %d n'appartient plus au joueur %d\n", a.CampID, a.JoueurID)
	}
}
