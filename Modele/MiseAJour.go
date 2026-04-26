package Modele

type MiseAJour struct {
	Type    string
	Donnees []byte
}

func NewMiseAJour(Type string, Donnees []byte) *MiseAJour {
	return &MiseAJour{Type: Type, Donnees: Donnees}
}

func (m *MiseAJour) getType() string {
	return m.Type
}

func (m *MiseAJour) getDonnees() []byte {
	return m.Donnees
}
