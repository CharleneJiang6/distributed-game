package main

import (
    "encoding/json"
    "flag"
    "fmt"
    "log"
    "net/http"
    "path/filepath"
    "time"

    "github.com/gorilla/websocket"

    ej "sr05_projet/Etat"
    cs "sr05_projet/Constante"
)

var upgrader = websocket.Upgrader{
    CheckOrigin: func(r *http.Request) bool { return true },
}

var ws *websocket.Conn = nil

type CampView struct {
    ID           int    `json:"id"`
    Nom          string `json:"nom"`
    Proprietaire int    `json:"proprietaireId"`
    NbSoldats    int    `json:"nbSoldats"`
    Voisins      []int  `json:"voisins"`
}

type JoueurView struct {
    ID         int    `json:"id"`
    Pseudonyme string `json:"pseudonyme"`
    CampActuel int    `json:"campActuelId"`
    EstVivant  bool   `json:"estVivant"`
}

type StateView struct {
    Camps   []CampView   `json:"camps"`
    Joueurs []JoueurView `json:"joueurs"`
}

func buildStateView() StateView {
    camps := []CampView{}
    for _, c := range cs.Camps {
        camps = append(camps, CampView{
            ID:           c.GetId(),
            Nom:          c.GetNom(),
            Proprietaire: c.GetProprietaireId(),
            NbSoldats:    c.GetNbSoldats(),
            Voisins:      c.GetVoisins(),
        })
    }

    joueurs := []JoueurView{}
    for _, j := range cs.Joueurs {
        joueurs = append(joueurs, JoueurView{
            ID:         j.GetId(),
            Pseudonyme: j.GetPseudonyme(),
            CampActuel: j.GetCampActuelId(),
            EstVivant:  j.GetEstVivant(),
        })
    }

    return StateView{Camps: camps, Joueurs: joueurs}
}

func ws_send(msg []byte) {
    if ws == nil {
        log.Println("ws_send: websocket non ouverte")
        return
    }
    err := ws.WriteMessage(websocket.TextMessage, msg)
    if err != nil {
        log.Println("ws_send WriteMessage:", err)
    }
}

func do_send() {
    for {
        sv := buildStateView()
        data, err := json.Marshal(sv)
        if err == nil {
            ws_send(data)
        } else {
            log.Println("marshal state:", err)
        }
        time.Sleep(4 * time.Second)
    }
}

func do_webserver(w http.ResponseWriter, r *http.Request) {
    // Serve the client.html from the Web folder
    path := filepath.Join("Web", "client.html")
    http.ServeFile(w, r, path)
}

func do_websocket(w http.ResponseWriter, r *http.Request) {
    cnx, err := upgrader.Upgrade(w, r, nil)
    if err != nil {
        log.Println("upgrade:", err)
        return
    }
    ws = cnx
    defer func() {
        ws = nil
        cnx.Close()
    }()

    for {
        _, message, err := cnx.ReadMessage()
        if err != nil {
            log.Println("read:", err)
            return
        }
        // Log the message and also echo back an acknowledgement
        log.Printf("Réception client websocket: %s\n", string(message))
        ack := fmt.Sprintf("ACK: %s", string(message))
        cnx.WriteMessage(websocket.TextMessage, []byte(ack))
    }
}

func main() {
    var port = flag.String("port", "4444", "n° de port")
    var addr = flag.String("addr", "localhost", "nom/adresse machine")
    flag.Parse()

    // Build initial state (uses constants provided in project)
    _ = ej.NewEtatJeu(cs.Camps, cs.Joueurs) // ensure package is referenced if needed

    http.HandleFunc("/", do_webserver)
    http.HandleFunc("/ws", do_websocket)

    go do_send()

    bind := *addr + ":" + *port
    log.Printf("Starting webserver on %s — open http://%s/ in your browser\n", bind, bind)
    log.Fatal(http.ListenAndServe(bind, nil))
}
