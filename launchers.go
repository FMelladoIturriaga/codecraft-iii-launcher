package main

// Launcher es lo que cambia entre Prism, el launcher oficial y Modrinth App.
type Launcher interface {
	ID() string
	Nombre() string
	// Detectar dice si está en el PC y un detalle corto para la tarjeta.
	Detectar() Deteccion
	// Preparar crea el perfil o la instancia y devuelve la carpeta del juego
	// (la que tiene mods/, config/, servers.dat). gestionaMods=false significa
	// que el launcher instala los mods por su cuenta (Modrinth la primera vez).
	Preparar(m Manifiesto, e *Estado, avisar func(string)) (carpeta string, gestionaMods bool, err error)
	// Listo dice si el perfil o la instancia siguen bien (por si el jugador
	// los borró o movió); si no, Jugar repara antes de abrir.
	Listo(m Manifiesto, e Estado) bool
	Jugar(m Manifiesto, e Estado) error
	// Quitar borra el perfil o la instancia. Devuelve un aviso si el jugador
	// tiene que hacer algo a mano.
	Quitar(e Estado) (aviso string, err error)
}

type Deteccion struct {
	ID         string `json:"id"`
	Nombre     string `json:"nombre"`
	Encontrado bool   `json:"encontrado"`
	Detalle    string `json:"detalle"`
}

func launchers() []Launcher {
	return []Launcher{&prism{}, &oficial{}, &modrinth{}}
}

func launcherPorID(id string) Launcher {
	for _, l := range launchers() {
		if l.ID() == id {
			return l
		}
	}
	return &prism{}
}
