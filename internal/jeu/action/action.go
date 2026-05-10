package action

import (
	"encoding/json"
	"fmt"
	constante "sr05_projet/internal/constantes"
	etat "sr05_projet/internal/jeu/etat"
	md "sr05_projet/internal/jeu/modeles"
	"sr05_projet/pkg/affichage"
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

	proprietaireCamp := etat.GetJoueurById(campSource.GetProprietaireId())
	// Vérifier que le joueur fait partie de l'équipe qui possède le camp source et qu'il se trouve bien dans ce camp
	if proprietaireCamp == nil || proprietaireCamp.GetEquipeId() != joueur.GetEquipeId() || joueur.GetCampActuelId() != a.CampSourceID {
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
	proprietaireCamp := etat.GetJoueurById(campSource.GetProprietaireId())
	if joueurAttaquant == nil || campSource == nil || campDestination == nil {
		return
	}

	if joueurAttaquant.GetEstElimine() == constante.ELIMINE || joueurAttaquant.GetEstVivant() != constante.VIVANT || proprietaireCamp == nil || proprietaireCamp.GetEquipeId() != joueurAttaquant.GetEquipeId() || campSource.GetNbSoldats() < nbSoldats {
		// L'action n'est plus valide au moment de l'exécution (ex: le joueur a été tué entre temps, ou les soldats ont été utilisés dans une autre action)
		affichage.AffichageW("app", fmt.Sprintf("[DEBUG] Action EnvoyerSoldats annulée : Incohérence (mort, perte du camp ou manque de soldats) pour le joueur %d\n", a.JoueurID))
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

	} else {
		// Le camp destination est neutre, on considère qu'il est allié pour permettre la conquête sans combat
		estAllie = true
	}
	if estAllie {
		// Si le camp destination est allié, on ajoute simplement les soldats
		campDestination.AjouterSoldats(nbSoldats)
		if proprioCibleID == -1 {
			// Si le camp était neutre, il devient la propriété du joueur
			campDestination.SetProprietaireId(a.JoueurID)
		}
	} else {
		// Si le camp destination est ennemi, on compare les forces pour déterminer l'issue du combat
		forceAttaquant := float64(nbSoldats)
		forceDefenseur := float64(campDestination.GetNbSoldats())
		//var herosDefenseur *md.Joueur
		herosDefenseurs := make([]*md.Joueur, 0)
		// On ajoute la force du héros à la défense
		for _, j := range etat.Joueurs {
			if j.GetCampActuelId() == a.CampDestinationID && j.GetEquipeId() != joueurAttaquant.GetEquipeId() && j.GetEstVivant() == constante.VIVANT {
				herosDefenseurs = append(herosDefenseurs, j)
				// On ajoute dynamiquement la valeur du héros à la défense totale
				forceDefenseur += j.GetValeurHero()
			}
		}

		// Résolution du combat : on compare les forces totales pour déterminer le résultat
		if forceAttaquant > forceDefenseur+1.0 {
			// VICTOIRE : L'attaquant prend le contrôle du camp
			campDestination.SetProprietaireId(a.JoueurID)

			// Les soldats survivants de l'attaquant occupent le camp
			survivants := int(forceAttaquant - forceDefenseur)
			if survivants < 0 {
				survivants = 0
			}
			campDestination.SetNbSoldats(survivants)

			// Le(s) héros défenseur meurt(ent) dans l'assaut
			if len(herosDefenseurs) > 0 {
				for _, herosDefenseur := range herosDefenseurs {
					affichage.AffichageS("app", fmt.Sprintf("\n⚔️ Le camp %d est tombé ! Le héros ennemi (Joueur %d) a été tué dans l'assaut !\n", a.CampDestinationID, herosDefenseur.GetId()))

					nouveauCamp := etat.TrouverCampDeRespawn(herosDefenseur.GetId())
					if nouveauCamp == -1 {
						herosDefenseur.SetEstElimine(constante.ELIMINE)
						herosDefenseur.SetCampActuelId(-1)
						affichage.AffichageS("app", fmt.Sprintf("💀 JOUEUR %d ÉLIMINÉ : Plus aucune base de repli !\n", herosDefenseur.GetId()))
					} else {
						herosDefenseur.SetEstVivant(constante.MORT)
						herosDefenseur.SetTimerRespawn(time.Now().Unix() + 10)
						herosDefenseur.SetCampActuelId(nouveauCamp)
						affichage.AffichageS("app", fmt.Sprintf("⏳ Joueur %d respawn au Camp %d dans 10s...\n", herosDefenseur.GetId(), nouveauCamp))
					}
				}
			}

		} else {
			//DEFAITE OU MATCH NUL : Le camp reste sous le contrôle du défenseur, mais les soldats sont perdus dans le combat
			// On calcule ce qu'il reste de la défense totale
			forceRestante := forceDefenseur - forceAttaquant

			if len(herosDefenseurs) > 0 {
				for _, herosDefenseur := range herosDefenseurs {
					valeurDuHero := herosDefenseur.GetValeurHero()

					if forceRestante >= valeurDuHero {
						// Il survit. On enlève sa valeur pour connaître le nombre de simples soldats restants.
						survivantsDef := int(forceRestante - valeurDuHero)
						campDestination.SetNbSoldats(survivantsDef)

					} else {
						// Le héros meurt car la force restante ne couvre plus sa "santé"
						campDestination.SetNbSoldats(0)
						affichage.AffichageS("app", fmt.Sprintf("\n⚔️ L'assaut a été repoussé, mais le héros défenseur (Joueur %d) y a laissé la vie !\n", herosDefenseur.GetId()))

						nouveauCamp := etat.TrouverCampDeRespawn(herosDefenseur.GetId())
						if nouveauCamp == -1 {
							herosDefenseur.SetEstElimine(constante.ELIMINE)
							herosDefenseur.SetCampActuelId(-1)
							affichage.AffichageS("app", fmt.Sprintf("💀 JOUEUR %d ÉLIMINÉ : Plus de base de repli !\n", herosDefenseur.GetId()))
						} else {
							herosDefenseur.SetEstVivant(constante.MORT)
							herosDefenseur.SetTimerRespawn(time.Now().Unix() + 10)
							herosDefenseur.SetCampActuelId(nouveauCamp)
							affichage.AffichageS("app", fmt.Sprintf("⏳ Joueur %d respawn au Camp %d dans 10s...\n", herosDefenseur.GetId(), nouveauCamp))
						}
					}
				}
			} else {
				// Pas de héros en défense, conversion classique
				survivantsDef := int(forceRestante)
				if survivantsDef < 0 {
					survivantsDef = 0
				}
				campDestination.SetNbSoldats(survivantsDef)
			}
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
		affichage.AffichageW("app", fmt.Sprintf("[DEBUG] Déplacement annulé : Le joueur %d est mort ou n'est plus sur le camp source %d\n", a.JoueurID, a.CampSourceID))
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
			affichage.AffichageS("app", "Mort du héros ! Recherche d'un point de respawn...")
			nouveauCamp := etat.TrouverCampDeRespawn(joueurAttaquant.GetId())
			if nouveauCamp == -1 {
				//Elimination du joueur : plus aucune base alliée disponible pour le respawn
				joueurAttaquant.SetEstElimine(constante.ELIMINE)
				joueurAttaquant.SetCampActuelId(-1) // Le joueur n'est plus sur la carte
				affichage.AffichageS("app", fmt.Sprintf("\n💀 JOUEUR %d ÉLIMINÉ : Plus aucune base alliée disponible !\n", a.JoueurID))
			} else {
				// Mort temporaire du joueur, avec respawn après un délai
				joueurAttaquant.SetEstVivant(constante.MORT)
				// On définit la résurrection dans 10 secondes par exemple
				joueurAttaquant.SetTimerRespawn(time.Now().Unix() + 10)
				// On le place virtuellement sur son futur camp de respawn (mais il est invisible/inactif)
				joueurAttaquant.SetCampActuelId(nouveauCamp)
				affichage.AffichageS("app", fmt.Sprintf("\n⏳ Joueur %d est mort. Respawn au Camp %d dans 10s...\n", a.JoueurID, nouveauCamp))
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
		affichage.AffichageW("app", fmt.Sprintf("[DEBUG] Spawn annulé : Le camp %d n'appartient plus au joueur %d\n", a.CampID, a.JoueurID))
	}
}

type ActionVerifierRespawn struct {
	JoueurID int `json:"j_id"`
}

func (a *ActionVerifierRespawn) EstValide(etat *etat.EtatJeu) bool {
	// Action pour verifier l'existence d'un camp de respawn
	joueur := etat.GetJoueurById(a.JoueurID)
	if joueur.GetEstVivant() {
		// Le joueur est vivant, il n'a pas besoin de respawn
		return false
	}
	return true
}

func (a *ActionVerifierRespawn) CreerMiseAJour() md.MiseAJour {
	donnees, _ := json.Marshal(a)
	return md.MiseAJour{
		Type:    "VerifierRespawn",
		Donnees: donnees,
	}
}

func (a *ActionVerifierRespawn) Executer(etat *etat.EtatJeu) {
	joueur := etat.GetJoueurById(a.JoueurID)
	if joueur == nil {
		return
	}
	if !joueur.GetEstVivant() {
		// Le joueur est mort et on vérifie si son timer de respawn est écoulé et qu'il peut réapparaître
		if time.Now().Unix() >= joueur.GetTimerRespawn() {
			// Le timer est écoulé, le joueur peut respawn
			nouveauCamp := etat.TrouverCampDeRespawn(joueur.GetId())
			if nouveauCamp != -1 {
				joueur.SetEstVivant(constante.VIVANT)
				joueur.SetCampActuelId(nouveauCamp)
				affichage.AffichageS("app", fmt.Sprintf("\n🔄 Joueur %d a respawn au Camp %d !\n", a.JoueurID, nouveauCamp))
			}
		}
	}
}

type ActionSnapshot struct {
}

func (a *ActionSnapshot) EstValide(etat *etat.EtatJeu) bool {
	return true
}

func (a *ActionSnapshot) CreerMiseAJour() md.MiseAJour {
	return md.MiseAJour{
		Type: "Snapshot",
	}
}

func (a *ActionSnapshot) Executer(etat *etat.EtatJeu) {
}
