package Modele

import "strconv"

type Camp struct {
	id             int
	nom            string
	proprietaireId int
	nbSoldats      int
	voisins        []int
}

func (c *Camp) getId() int {
	return c.id
}
func (c *Camp) getNom() string {
	return c.nom
}
func (c *Camp) getProprietaireId() int {
	return c.proprietaireId
}
func (c *Camp) getNbSoldats() int {
	return c.nbSoldats
}
func (c *Camp) getVoisins() []int {
	return c.voisins
}
func (c *Camp) setId(id int) {
	c.id = id
}
func (c *Camp) setNom(nom string) {
	c.nom = nom
}
func (c *Camp) setProprietaireId(proprietaireId int) {
	c.proprietaireId = proprietaireId
}
func (c *Camp) setNbSoldats(nbSoldats int) {
	c.nbSoldats = nbSoldats
}
func (c *Camp) setVoisins(voisins []int) {
	c.voisins = voisins
}

func (c *Camp) ajouterSoldats(nb int) {
	c.nbSoldats += nb
}

func (c *Camp) retirerSoldats(nb int) {
	c.nbSoldats -= nb
	if c.nbSoldats < 0 {
		c.nbSoldats = 0
	}
}

func (c *Camp) estVoisin(voisinId int) bool {
	for _, v := range c.voisins {
		if v == voisinId {
			return true
		}
	}
	return false
}

func (c *Camp) voisinToString() string {
	result := ""
	for _, v := range c.voisins {
		result += strconv.Itoa(v) + " "
	}
	return result
}

func (c *Camp) ToString() string {

	return "Camp{id: " + strconv.Itoa(c.id) + ", nom: " + c.nom + ", proprietaireId: " + strconv.Itoa(c.proprietaireId) + ", nbSoldats: " + strconv.Itoa(c.nbSoldats) + ", voisins: "
}

func NewCamp(id int, nom string, proprietaireId int, nbSoldats int, voisins []int) *Camp {
	return &Camp{id: id, nom: nom, proprietaireId: proprietaireId, nbSoldats: nbSoldats, voisins: voisins}
}

func (c *Camp) ajouterVoisin(voisinId int) {
	c.voisins = append(c.voisins, voisinId)
}

func (c *Camp) retirerVoisin(voisinId int) {
	for i, v := range c.voisins {
		if v == voisinId {
			c.voisins = append(c.voisins[:i], c.voisins[i+1:]...)
			return
		}
	}
}

func (c *Camp) resoudreCombat(attaquantId int, nbAttaquants int) {
	if nbAttaquants > c.nbSoldats {
		c.nbSoldats = nbAttaquants - c.nbSoldats
		c.proprietaireId = attaquantId
	} else {
		c.nbSoldats -= nbAttaquants
	}
}
