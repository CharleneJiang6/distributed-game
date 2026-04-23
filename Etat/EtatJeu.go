package etat

import (
	"sr05_projet/Modele"
)

type EtatJeu struct {
	Camps   map[int]*Modele.Camp
	Joueurs map[int]*Modele.Joueur
}

func NewEtatJeu(camps map[int]*Modele.Camp, joueurs map[int]*Modele.Joueur) *EtatJeu {
	return &EtatJeu{Camps: camps, Joueurs: joueurs}
}

func (e *EtatJeu) getCamps() map[int]*Modele.Camp {
	return e.Camps
}

func (e *EtatJeu) getJoueurs() map[int]*Modele.Joueur {
	return e.Joueurs
}

func (e *EtatJeu) setCamps(camps map[int]*Modele.Camp) {
	e.Camps = camps
}

func (e *EtatJeu) setJoueurs(joueurs map[int]*Modele.Joueur) {
	e.Joueurs = joueurs
}

func (e *EtatJeu) getCampById(id int) *Modele.Camp {
	return e.Camps[id]
}

func (e *EtatJeu) getJoueurById(id int) *Modele.Joueur {
	return e.Joueurs[id]
}

func (e *EtatJeu) toString() string {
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


