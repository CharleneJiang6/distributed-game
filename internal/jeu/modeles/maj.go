package modeles

type MiseAJour struct {
	Type    string
	Donnees []byte
}

func NewMiseAJour(Type string, Donnees []byte) *MiseAJour {
	return &MiseAJour{Type: Type, Donnees: Donnees}
}

func (m *MiseAJour) GetType() string {
	return m.Type
}

func (m *MiseAJour) GetDonnees() []byte {
	return m.Donnees
}

func (m *MiseAJour) SetType(Type string) {
	m.Type = Type
}
func (m *MiseAJour) SetDonnees(Donnees []byte) {
	m.Donnees = Donnees
}

func (m *MiseAJour) ToString() string {
	return "Type: " + m.Type + ", Donnees: " + string(m.Donnees)
}
