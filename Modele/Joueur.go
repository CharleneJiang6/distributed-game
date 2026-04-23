package Modele

import "strconv"

type Joueur struct {
	id           int
	equipeId     int
	campActuelId int
	estVivant    bool
	pseudonyme   string
	valeurHero   float64
}

func (j *Joueur) getId() int {
	return j.id
}
func (j *Joueur) getEquipeId() int {
	return j.equipeId
}
func (j *Joueur) getCampActuelId() int {
	return j.campActuelId
}
func (j *Joueur) getEstVivant() bool {
	return j.estVivant
}
func (j *Joueur) getPseudonyme() string {
	return j.pseudonyme
}
func (j *Joueur) setId(id int) {
	j.id = id
}
func (j *Joueur) setEquipeId(equipeId int) {
	j.equipeId = equipeId
}
func (j *Joueur) setCampActuelId(campActuelId int) {
	j.campActuelId = campActuelId
}
func (j *Joueur) setEstVivant(estVivant bool) {
	j.estVivant = estVivant
}
func (j *Joueur) setPseudonyme(pseudonyme string) {
	j.pseudonyme = pseudonyme
}

func (j *Joueur) ToString() string {
	return "Joueur{id: " + strconv.Itoa(j.id) + ", equipeId: " + strconv.Itoa(j.equipeId) + ", campActuelId: " + strconv.Itoa(j.campActuelId) + ", estVivant: " + strconv.FormatBool(j.estVivant) + ", pseudonyme: " + j.pseudonyme + ", valeurHero: " + strconv.FormatFloat(j.valeurHero, 'f', 1, 64) + "}"
}

func NewJoueur(id int, equipeId int, campActuelId int, estVivant bool, pseudonyme string) *Joueur {
	return &Joueur{id: id, equipeId: equipeId, campActuelId: campActuelId, estVivant: estVivant, pseudonyme: pseudonyme, valeurHero: 1.5}
}

func (j *Joueur) getValeurHero() float64 {
	return j.valeurHero
}
