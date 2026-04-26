package Modele

import "strconv"

type Camp struct {
	id             int
	nom            string
	proprietaireId int
	nbSoldats      int
	voisins        []int
}

func (c *Camp) GetId() int {
	return c.id
}
func (c *Camp) GetNom() string {
	return c.nom
}
func (c *Camp) GetProprietaireId() int {
	return c.proprietaireId
}
func (c *Camp) GetNbSoldats() int {
	return c.nbSoldats
}
func (c *Camp) GetVoisins() []int {
	return c.voisins
}
func (c *Camp) SetId(id int) {
	c.id = id
}
func (c *Camp) SetNom(nom string) {
	c.nom = nom
}
func (c *Camp) SetProprietaireId(proprietaireId int) {
	c.proprietaireId = proprietaireId
}
func (c *Camp) SetNbSoldats(nbSoldats int) {
	c.nbSoldats = nbSoldats
}
func (c *Camp) SetVoisins(voisins []int) {
	c.voisins = voisins
}

func (c *Camp) AjouterSoldats(nb int) {
	c.nbSoldats += nb
}

func (c *Camp) RetirerSoldats(nb int) {
	c.nbSoldats -= nb
	if c.nbSoldats < 0 {
		c.nbSoldats = 0
	}
}

func (c *Camp) EstVoisin(voisinId int) bool {
	for _, v := range c.voisins {
		if v == voisinId {
			return true
		}
	}
	return false
}

func (c *Camp) VoisinToString() string {
	result := ""
	for _, v := range c.voisins {
		result += strconv.Itoa(v) + " "
	}
	return result
}

func (c *Camp) ToString() string {

	return "Camp{id: " + strconv.Itoa(c.id) + ", nom: " + c.nom + ", proprietaireId: " + strconv.Itoa(c.proprietaireId) + ", nbSoldats: " + strconv.Itoa(c.nbSoldats) + ", voisins: "
}

func NewCamp(id int, nom string, nbSoldats int, voisins []int, proprietaireId ...int) *Camp {
	ownerID := -1
	if len(proprietaireId) > 0 {
		ownerID = proprietaireId[0]
	}
	return &Camp{id: id, nom: nom, proprietaireId: ownerID, nbSoldats: nbSoldats, voisins: voisins}
}

func (c *Camp) AjouterVoisin(voisinId int) {
	c.voisins = append(c.voisins, voisinId)
}

func (c *Camp) RetirerVoisin(voisinId int) {
	for i, v := range c.voisins {
		if v == voisinId {
			c.voisins = append(c.voisins[:i], c.voisins[i+1:]...)
			return
		}
	}
}

func (c *Camp) ResoudreCombat(attaquantId int, nbAttaquants int) {
	if nbAttaquants > c.nbSoldats {
		c.nbSoldats = nbAttaquants - c.nbSoldats
		c.proprietaireId = attaquantId
	} else {
		c.nbSoldats -= nbAttaquants
	}
}
