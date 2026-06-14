package etat

import (
	constante "sr05_projet/internal/constantes"
	"sr05_projet/internal/jeu/modeles"

	"strconv"
)

type EtatJeu struct {
	Camps   map[int]*modeles.Camp
	Joueurs map[int]*modeles.Joueur
}

func NewEtatJeu(camps map[int]*modeles.Camp, joueurs map[int]*modeles.Joueur) *EtatJeu {
	return &EtatJeu{Camps: camps, Joueurs: joueurs}
}

func (e *EtatJeu) GetCamps() map[int]*modeles.Camp {
	return e.Camps
}

func (e *EtatJeu) GetJoueurs() map[int]*modeles.Joueur {
	return e.Joueurs
}

func (e *EtatJeu) SetCamps(camps map[int]*modeles.Camp) {
	e.Camps = camps
}

func (e *EtatJeu) SetJoueurs(joueurs map[int]*modeles.Joueur) {
	e.Joueurs = joueurs
}

func (e *EtatJeu) GetCampById(id int) *modeles.Camp {
	return e.Camps[id]
}

func (e *EtatJeu) GetJoueurById(id int) *modeles.Joueur {
	return e.Joueurs[id]
}

func (e *EtatJeu) ToString() string {
	res := "EtatJeu{\nCamps:\n"
	for _, camp := range e.Camps {
		res += camp.ToString() + "\n"
	}
	res += "}\nJoueurs:\n"
	for _, joueur := range e.Joueurs {
		res += joueur.ToString() + "\n"
	}
	res += "}"
	return res
}

func (etat *EtatJeu) SontAllies(joueurID1, joueurID2 int) bool {
	j1 := etat.GetJoueurById(joueurID1)
	j2 := etat.GetJoueurById(joueurID2)
	if j1 == nil || j2 == nil {
		return false
	}
	return j1.GetEquipeId() == j2.GetEquipeId()
}

func (etat *EtatJeu) TrouverCampDeRespawn(joueurID int) int {
	j := etat.GetJoueurById(joueurID)

	// base d'origine
	baseOrigine := etat.GetCampById(j.GetBaseApparitionId())
	if baseOrigine.GetProprietaireId() == joueurID || etat.SontAllies(joueurID, baseOrigine.GetProprietaireId()) {
		return j.GetBaseApparitionId()
	}

	// L'autre base de son équipe (le spawn du coéquipier)
	// On parcourt tous les camps pour trouver le camp allié qui est un point de spawn
	for _, camp := range etat.Camps {
		if etat.SontAllies(joueurID, camp.GetProprietaireId()) {
			if camp.GetId() == constante.APPARITIONBLEU1 || camp.GetId() == constante.APPARITIONBLEU2 ||
				camp.GetId() == constante.APPARITIONROUGE1 || camp.GetId() == constante.APPARITIONROUGE2 {
				return camp.GetId()
			}
		}
	}

	// Si l'équipe n'a plus aucun camp, le joueur est éliminé du jeu (respawn impossible)
	return -1
}

func (etat *EtatJeu) NouveauJoueur(newIDStr string) {
	newID, _ := strconv.Atoi(newIDStr)
	Joueurs := etat.GetJoueurs()
	teamIDcount := 0
	for _, joueur := range Joueurs {
		if joueur.GetEquipeId() == 1 {
			teamIDcount++
		} else {
			teamIDcount--
		}
	}
	pseudo := "Joueur " + strconv.Itoa(newID+1)
	team := 0
	if teamIDcount >= 0 {
		team = 2
	} else {
		team = 1
	}
	Joueur := modeles.NewJoueur(newID+1, team, 1+team, 1+team, constante.VIVANT, pseudo)
	Joueurs[len(Joueurs)+1] = Joueur
	etat.SetJoueurs(Joueurs)
}

func (etat *EtatJeu) SupprimerJoueur(joueurIDStr string) {
	joueurID, _ := strconv.Atoi(joueurIDStr)
	Joueurs := etat.GetJoueurs()
	delete(Joueurs, joueurID+1)
	etat.SetJoueurs(Joueurs)
}
