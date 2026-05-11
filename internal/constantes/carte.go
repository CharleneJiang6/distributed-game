package constantes

import "sr05_projet/internal/jeu/modeles"

var (
	Camp1   = modeles.NewCamp(APPARITIONBLEU1, "Camp 1", 10, []int{5, 6}, 1)
	Camp2   = modeles.NewCamp(APPARITIONROUGE1, "Camp 3", 10, []int{8, 9}, 3)
	Camp3   = modeles.NewCamp(APPARITIONBLEU2, "Camp 2", 10, []int{5, 6}, 2)
	Camp4   = modeles.NewCamp(APPARITIONROUGE2, "Camp 4", 10, []int{8, 9}, 4)
	Joueur1 = modeles.NewJoueur(1, BLEU, APPARITIONBLEU1, APPARITIONBLEU1, VIVANT, "Joueur 1")
	Joueur2 = modeles.NewJoueur(2, BLEU, APPARITIONBLEU2, APPARITIONBLEU2, VIVANT, "Joueur 2")
	Joueur3 = modeles.NewJoueur(3, ROUGE, APPARITIONROUGE1, APPARITIONROUGE1, VIVANT, "Joueur 3")
	Joueur4 = modeles.NewJoueur(4, ROUGE, APPARITIONROUGE2, APPARITIONROUGE2, VIVANT, "Joueur 4")

	Camp5  = modeles.NewCamp(5, "Camp 5", 0, []int{1, 2, 7, 10})
	Camp6  = modeles.NewCamp(6, "Camp 6", 0, []int{1, 2, 7, 11})
	Camp7  = modeles.NewCamp(7, "Camp 7", 0, []int{5, 6, 8, 9})
	Camp8  = modeles.NewCamp(8, "Camp 8", 0, []int{3, 4, 7, 10})
	Camp9  = modeles.NewCamp(9, "Camp 9", 0, []int{3, 4, 7, 11})
	camp10 = modeles.NewCamp(10, "Camp 10", 0, []int{5, 8})
	camp11 = modeles.NewCamp(11, "Camp 11", 0, []int{6, 9})

	Camps   = map[int]*modeles.Camp{Camp1.GetId(): Camp1, Camp2.GetId(): Camp2, Camp3.GetId(): Camp3, Camp4.GetId(): Camp4, Camp5.GetId(): Camp5, Camp6.GetId(): Camp6, Camp7.GetId(): Camp7, Camp8.GetId(): Camp8, Camp9.GetId(): Camp9, camp10.GetId(): camp10, camp11.GetId(): camp11}
	Joueurs = map[int]*modeles.Joueur{Joueur1.GetId(): Joueur1, Joueur2.GetId(): Joueur2, Joueur3.GetId(): Joueur3, Joueur4.GetId(): Joueur4}
)
