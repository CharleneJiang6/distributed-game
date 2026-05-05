package etat

import (
	"fmt"
	"math"
	"sort"
	constante "sr05_projet/internal/constantes"
	"sr05_projet/internal/jeu/modeles"
	"strings"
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

func AfficherCarteTable(camps map[int]*modeles.Camp, joueurs map[int]*modeles.Joueur) {
	fmt.Println("\n=== ÉTAT GLOBAL DE LA CARTE ===")
	fmt.Printf("%-5s | %-12s | %-15s | %-7s | %-15s | %s\n", "ID", "Nom", "Propriétaire", "Soldats", "Joueurs Présents", "Connexions")
	fmt.Println(strings.Repeat("-", 85))

	// Trier les IDs des camps
	idsCamps := make([]int, 0, len(camps))
	for id := range camps {
		idsCamps = append(idsCamps, id)
	}
	sort.Ints(idsCamps)

	for _, id := range idsCamps {
		camp := camps[id]

		//Détermine le propriétaire
		nomProprietaire := "Neutre"
		if propID := camp.GetProprietaireId(); propID != -1 {
			if prop, ok := joueurs[propID]; ok {
				nomProprietaire = prop.GetPseudonyme()
			}
		}

		//Identifie les joueurs présents dans le camp
		nomsJoueurs := []string{}
		for _, joueur := range joueurs {
			if joueur.GetCampActuelId() == camp.GetId() {
				nomsJoueurs = append(nomsJoueurs, joueur.GetPseudonyme())
			}
		}
		labelJoueurs := strings.Join(nomsJoueurs, ", ")
		if len(nomsJoueurs) == 0 {
			labelJoueurs = "Aucun"
		}

		// Affiche les connexions (voisins)
		voisins := camp.GetVoisins()
		stringVoisins := make([]string, len(voisins))
		for i, vID := range voisins {
			stringVoisins[i] = fmt.Sprintf("%d", vID)
		}
		labelVoisins := strings.Join(stringVoisins, " -> ")

		// Affichage formaté de la ligne du camp
		fmt.Printf("%-5d | %-12s | %-15s | %-7d | %-15s | %s\n",
			camp.GetId(), camp.GetNom(), nomProprietaire, camp.GetNbSoldats(), labelJoueurs, labelVoisins)
	}
	fmt.Println(strings.Repeat("-", 85))
	fmt.Println()
}

// AfficherCarteGraphique dessine la carte directement dans le terminal
func AfficherCarteGraphique(camps map[int]*modeles.Camp, joueurs map[int]*modeles.Joueur) {
	const largeur = 100
	const hauteur = 18

	//Création d'une grille temporaire (tableau 2D)
	var grille [hauteur][largeur]string
	for y := 0; y < hauteur; y++ {
		for x := 0; x < largeur; x++ {
			grille[y][x] = " "
		}
	}

	//Coordonnées (X, Y) fixes pour les camps
	positions := map[int][2]int{
		1: {10, 2},  // Apparition Bleu 1
		2: {10, 14}, // Apparition Bleu 2
		3: {85, 2},  // Apparition Rouge 1
		4: {85, 14}, // Apparition Rouge 2
		5: {30, 5},
		6: {30, 11},
		7: {55, 8},
		8: {70, 8},
		9: {70, 12},
	}

	//Tracer les lignes (Connexions)
	for id, camp := range camps {
		p1, ok := positions[id]
		if !ok {
			continue
		}

		for _, voisinID := range camp.GetVoisins() {
			p2, ok2 := positions[voisinID]
			if !ok2 {
				continue
			}

			// Algorithme de tracé de ligne
			x0, y0, x1, y1 := p1[0], p1[1], p2[0], p2[1]
			dx := int(math.Abs(float64(x1 - x0)))
			dy := int(-math.Abs(float64(y1 - y0)))
			sx, sy := -1, -1
			if x0 < x1 {
				sx = 1
			}
			if y0 < y1 {
				sy = 1
			}
			err := dx + dy

			for {
				if x0 >= 0 && x0 < largeur && y0 >= 0 && y0 < hauteur && grille[y0][x0] == " " {
					grille[y0][x0] = "\033[90m.\033[0m" // Pointillé gris
				}
				if x0 == x1 && y0 == y1 {
					break
				}
				e2 := 2 * err
				if e2 >= dy {
					err += dy
					x0 += sx
				}
				if e2 <= dx {
					err += dx
					y0 += sy
				}
			}
		}
	}

	//Préparer les noms des joueurs par camp
	joueursParCamp := make(map[int][]string)
	for _, joueur := range joueurs {
		campID := joueur.GetCampActuelId()
		joueursParCamp[campID] = append(joueursParCamp[campID], joueur.GetPseudonyme())
	}
	for campID := range joueursParCamp {
		sort.Strings(joueursParCamp[campID])
	}

	//Écrire les Camps (Nœuds) par-dessus les lignes
	for id, camp := range camps {
		pos, ok := positions[id]
		if !ok {
			continue
		}

		texte := fmt.Sprintf("[ %s : %d ]", camp.GetNom(), camp.GetNbSoldats())
		joueursTexte := ""
		if noms, ok := joueursParCamp[id]; ok && len(noms) > 0 {
			joueursTexte = strings.Join(noms, ",")
		}

		//Couleur selon le propriétaire (Bleu, Rouge ou Neutre)
		couleur := "\033[1;37m" // Blanc
		if camp.GetProprietaireId() == 1 || camp.GetProprietaireId() == 2 {
			couleur = "\033[1;36m" // Bleu
		} else if camp.GetProprietaireId() == 3 || camp.GetProprietaireId() == 4 {
			couleur = "\033[1;31m" // Rouge
		}

		// Placer le texte au centre de la coordonnée
		startX := pos[0] - len(texte)/2
		for i, char := range texte {
			cx := startX + i
			if cx >= 0 && cx < largeur && pos[1] >= 0 && pos[1] < hauteur {
				grille[pos[1]][cx] = fmt.Sprintf("%s%c\033[0m", couleur, char)
			}
		}

		if joueursTexte != "" {
			startXJoueurs := pos[0] - len(joueursTexte)/2
			for i, char := range joueursTexte {
				cx := startXJoueurs + i
				y := pos[1] + 1
				if cx >= 0 && cx < largeur && y >= 0 && y < hauteur {
					grille[y][cx] = fmt.Sprintf("\033[1;33m%c\033[0m", char)
				}
			}
		}
	}

	//Affichage final dans le terminal
	fmt.Println("\n" + strings.Repeat("-", largeur))
	for y := 0; y < hauteur; y++ {
		fmt.Println(strings.Join(grille[y][:], ""))
	}
	fmt.Println(strings.Repeat("-", largeur) + "\n")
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

	// Si l'équipe n'a plus AUCUN camp, le joueur est éliminé du jeu (respawn impossible)
	return -1
}
