package distribue

// File gère la file d'attente répartie
type File struct {
	entrees map[int]*EntreeFile
}

type EntreeFile struct {
	TypeMsg string
	Date    int
}

func NewFile() *File {
	return &File{
		entrees: make(map[int]*EntreeFile),
	}
}

// AjouterEntree ajoute ou met à jour une entrée dans la file
func (f *File) AjouterEntree(siteID int, typeMsg string, date int) {
	f.entrees[siteID] = &EntreeFile{TypeMsg: typeMsg, Date: date}
}

// GetEntree récupère une entrée
func (f *File) GetEntree(siteID int) *EntreeFile {
	return f.entrees[siteID]
}

// EstLaPlusAncienne vérifie si la requête du site est la plus ancienne
func (f *File) EstLaPlusAncienne(siteID int, nombreSites int) bool {
	maEntree := f.entrees[siteID]
	if maEntree == nil || maEntree.TypeMsg != "requete" {
		return false
	}

	maDate := maEntree.Date

	for k := 1; k <= nombreSites; k++ {
		if k == siteID {
			continue
		}

		autreEntree := f.entrees[k]
		if autreEntree == nil {
			continue
		}

		autreDate := autreEntree.Date
		if autreDate < maDate {
			return false
		}
		if autreDate == maDate && k < siteID {
			return false
		}
	}
	return true
}
