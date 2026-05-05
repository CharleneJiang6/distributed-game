package modeles

import "strconv"

type Joueur struct {
	id               int
	equipeId         int
	campActuelId     int
	BaseApparitionId int
	estVivant        bool
	estElimine       bool
	pseudonyme       string
	valeurHero       float64
	timerRespawn     int64
}

func (j *Joueur) GetId() int {
	return j.id
}
func (j *Joueur) GetEquipeId() int {
	return j.equipeId
}
func (j *Joueur) GetCampActuelId() int {
	return j.campActuelId
}
func (j *Joueur) GetEstVivant() bool {
	return j.estVivant
}
func (j *Joueur) GetPseudonyme() string {
	return j.pseudonyme
}
func (j *Joueur) SetId(id int) {
	j.id = id
}
func (j *Joueur) SetEquipeId(equipeId int) {
	j.equipeId = equipeId
}
func (j *Joueur) SetCampActuelId(campActuelId int) {
	j.campActuelId = campActuelId
}
func (j *Joueur) SetEstVivant(estVivant bool) {
	j.estVivant = estVivant
}
func (j *Joueur) SetPseudonyme(pseudonyme string) {
	j.pseudonyme = pseudonyme
}

func (j *Joueur) GetValeurHero() float64 {
	return j.valeurHero
}

func (j *Joueur) SetValeurHero(valeurHero float64) {
	j.valeurHero = valeurHero
}

func (j *Joueur) GetBaseApparitionId() int {
	return j.BaseApparitionId
}
func (j *Joueur) SetBaseApparitionId(baseApparitionId int) {
	j.BaseApparitionId = baseApparitionId
}

func (j *Joueur) SetTimerRespawn(timerRespawn int64) {
	j.timerRespawn = timerRespawn
}

func (j *Joueur) GetTimerRespawn() int64 {
	return j.timerRespawn
}

func (j *Joueur) SetEstElimine(estElimine bool) {
	j.estElimine = estElimine
}
func (j *Joueur) GetEstElimine() bool {
	return j.estElimine
}

func (j *Joueur) ToString() string {
	return "Joueur{id: " + strconv.Itoa(j.id) + ", equipeId: " + strconv.Itoa(j.equipeId) + ", campActuelId: " + strconv.Itoa(j.campActuelId) + ", estVivant: " + strconv.FormatBool(j.estVivant) + ", estElimine: " + strconv.FormatBool(j.estElimine) + ", pseudonyme: " + j.pseudonyme + ", valeurHero: " + strconv.FormatFloat(j.valeurHero, 'f', 1, 64) + "}"
}

func NewJoueur(id int, equipeId int, campActuelId int, baseApparitionId int, estVivant bool, pseudonyme string) *Joueur {
	return &Joueur{id: id, equipeId: equipeId, campActuelId: campActuelId, BaseApparitionId: campActuelId, estVivant: estVivant, estElimine: false, pseudonyme: pseudonyme, valeurHero: 1.5}
}
