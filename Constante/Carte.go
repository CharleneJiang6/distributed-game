package constante

import "sr05_projet/Modele"

var (
	Camp1   = Modele.NewCamp(APPARITIONBLEU1, "Camp 1", 10, []int{5, 6}, 1)
	Camp2   = Modele.NewCamp(APPARITIONROUGE1, "Camp 3", 10, []int{8, 9}, 3)
	Camp3   = Modele.NewCamp(APPARITIONBLEU2, "Camp 2", 10, []int{5, 6}, 2)
	Camp4   = Modele.NewCamp(APPARITIONROUGE2, "Camp 4", 10, []int{8, 9}, 4)
	Joueur1 = Modele.NewJoueur(1, BLEU, APPARITIONBLEU1, APPARITIONBLEU1, VIVANT, "Joueur 1")
	Joueur2 = Modele.NewJoueur(2, BLEU, APPARITIONBLEU2, APPARITIONBLEU2, VIVANT, "Joueur 2")
	Joueur3 = Modele.NewJoueur(3, ROUGE, APPARITIONROUGE1, APPARITIONROUGE1, VIVANT, "Joueur 3")
	Joueur4 = Modele.NewJoueur(4, ROUGE, APPARITIONROUGE2, APPARITIONROUGE2, VIVANT, "Joueur 4")

	Camp5 = Modele.NewCamp(5, "Camp 5", 0, []int{1, 2, 7})
	Camp6 = Modele.NewCamp(6, "Camp 6", 0, []int{1, 2, 7})
	Camp7 = Modele.NewCamp(7, "Camp 7", 0, []int{5, 6, 8, 9})
	Camp8 = Modele.NewCamp(8, "Camp 8", 0, []int{3, 4, 7})
	Camp9 = Modele.NewCamp(9, "Camp 9", 0, []int{3, 4, 7})

	Camps   = map[int]*Modele.Camp{Camp1.GetId(): Camp1, Camp2.GetId(): Camp2, Camp3.GetId(): Camp3, Camp4.GetId(): Camp4, Camp5.GetId(): Camp5, Camp6.GetId(): Camp6, Camp7.GetId(): Camp7, Camp8.GetId(): Camp8, Camp9.GetId(): Camp9}
	Joueurs = map[int]*Modele.Joueur{Joueur1.GetId(): Joueur1, Joueur2.GetId(): Joueur2, Joueur3.GetId(): Joueur3, Joueur4.GetId(): Joueur4}
)
