// Positions fixes des camps sur la carte.
const POSITIONS_CAMPS = {
  1: { x: 10, y: 20 },  3: { x: 88, y: 20 },
  2: { x: 10, y: 75 },  4: { x: 88, y: 75 },
  5: { x: 32, y: 35 },  6: { x: 32, y: 62 },
  7: { x: 55, y: 48 },  8: { x: 72, y: 35 },
  9: { x: 72, y: 62 }, 10: { x: 55, y: 20 },
  11: { x: 55, y: 75 },
};

// État local du client.
let etat = { camps: {}, joueurs: {}, timestamp: 0 };
let configuration = null;
let socketWeb = null;

// Suivi des sélections de l'utilisateur
let sourceSelectionnee = null;
let destinationSelectionnee = null;
let modeActuel = 'soldats'; // 'soldats' ou 'deplacement'

// Journal d'actions : affiche les événements en temps réel au joueur
function journal(message, type = 'info') {
  const conteneur = document.getElementById('log-list');
  const horaire = new Date().toLocaleTimeString('fr-FR', { hour12: false });
  const ligne = document.createElement('div');
  ligne.className = `log-entry ${type}`;
  ligne.innerHTML = `<span class="ts">${horaire}</span><span class="msg">${message}</span>`;
  conteneur.prepend(ligne);
  // Limite l'historique à 80 lignes pour ne pas saturer le DOM
  if (conteneur.children.length > 80) conteneur.lastChild.remove();
}

// Établit la connexion WebSocket avec le serveur
function connecterWebSocket() {
  const protocole = location.protocol === 'https:' ? 'wss' : 'ws';
  socketWeb = new WebSocket(`${protocole}://${location.host}/ws`);

  // À la connexion
  socketWeb.onopen = () => {
    definirEtatWS(true);
    journal('Connexion WebSocket établie', 'ok');
  };

  socketWeb.onclose = () => {
    definirEtatWS(false);
    journal('Connexion perdue — reconnexion dans 2s…', 'err');
    setTimeout(connecterWebSocket, 2000);
  };

  socketWeb.onerror = () => journal('Erreur WebSocket', 'err');

  // À la réception : parse et applique les mises à jour du moteur
  socketWeb.onmessage = (ev) => {
    try {
      const miseAJour = JSON.parse(ev.data);
      appliquerMiseAJour(miseAJour);
    } catch (e) {
      journal('Message WS invalide', 'err');
    }
  };
}

// Met à jour l'indicateur de statut WebSocket dans l'UI
function definirEtatWS(connecte) {
  const point = document.getElementById('ws-dot');
  point.className = 'status-dot' + (connecte ? ' connected' : '');
  document.getElementById('ws-status').textContent = connecte ? 'CONNECTÉ' : 'DÉCONNECTÉ';
}

// Fusion des mises à jour reçues depuis le serveur.
function appliquerMiseAJour(miseAJour) {
  // Merge les camps et joueurs
  for (const [id, camp] of Object.entries(miseAJour.camps)) {
    etat.camps[id] = camp;
  }
  for (const [id, joueur] of Object.entries(miseAJour.joueurs)) {
    etat.joueurs[id] = joueur;
  }
  etat.timestamp = miseAJour.timestamp;

  // Rafraîchit la carte et la liste des joueurs
  afficherCarte();
  afficherJoueurs();
  document.getElementById('timestamp').textContent = `HLG: ${etat.timestamp}`;
}

// Rendu de la carte et des camps.
function classeCamp(camp) {
  const proprio = camp.proprietaire;
  if (proprio === -1 || proprio === null) return 'neutral';
  const joueur = etat.joueurs[proprio];
  if (!joueur) return 'neutral';
  return joueur.equipe === 1 ? 'bleu' : 'rouge';
}

// Retourne le nom du propriétaire du camp
function nomProprietaire(camp) {
  if (camp.proprietaire === -1 || camp.proprietaire === null) return 'Neutre';
  const joueur = etat.joueurs[camp.proprietaire];
  return joueur ? joueur.pseudonyme : '?';
}

// Liste les héros vivants dans un camp
function herosDansCamp(idCamp) {
  return Object.values(etat.joueurs)
    .filter(j => j.campActuel === idCamp && j.vivant && !j.elimine)
    .map(j => j.pseudonyme);
}

// Rafraîchit l'affichage de la carte et des camps
function afficherCarte() {
  if (!configuration) return;
  const conteneurCarte = document.getElementById('game-map');
  const svg = document.getElementById('map-svg');

  // Trace les liaisons entre camps (une seule fois par arête)
  const aretesVues = new Set();
  for (const camp of configuration.camps) {
    const pos1 = POSITIONS_CAMPS[camp.id];
    if (!pos1) continue;
    for (const voisinId of (camp.voisins || [])) {
      const cle = [Math.min(camp.id, voisinId), Math.max(camp.id, voisinId)].join('-');
      if (aretesVues.has(cle)) continue;
      aretesVues.add(cle);
      const pos2 = POSITIONS_CAMPS[voisinId];
      if (!pos2) continue;
      let ligne = svg.querySelector(`line[data-edge="${cle}"]`);
      if (!ligne) {
        ligne = document.createElementNS('http://www.w3.org/2000/svg', 'line');
        ligne.setAttribute('data-edge', cle);
        ligne.setAttribute('class', 'map-edge');
        svg.appendChild(ligne);
      }
      ligne.setAttribute('x1', pos1.x);
      ligne.setAttribute('y1', pos1.y);
      ligne.setAttribute('x2', pos2.x);
      ligne.setAttribute('y2', pos2.y);
    }
  }
  svg.setAttribute('viewBox', '0 0 100 100');
  svg.setAttribute('preserveAspectRatio', 'none');

  // Crée ou met à jour chaque noeud de camp
  for (const campConf of configuration.camps) {
    const donneesCamp = etat.camps[campConf.id] || campConf;
    const pos = POSITIONS_CAMPS[campConf.id];
    if (!pos) continue;

    // Crée le noeud s'il n'existe pas
    let noeud = conteneurCarte.querySelector(`.camp-node[data-id="${campConf.id}"]`);
    if (!noeud) {
      noeud = document.createElement('div');
      noeud.className = 'camp-node';
      noeud.dataset.id = campConf.id;
      noeud.innerHTML = `
        <div class="camp-box">
          <div class="camp-name"></div>
          <div class="camp-soldiers"></div>
          <div class="camp-owner"></div>
          <div class="camp-hero"></div>
        </div>`;
      noeud.addEventListener('click', () => surClicCamp(campConf.id));
      conteneurCarte.appendChild(noeud);
    }

    noeud.style.left = pos.x + '%';
    noeud.style.top = pos.y + '%';

    const boite = noeud.querySelector('.camp-box');
    const classe = classeCamp(donneesCamp);
    boite.className = 'camp-box ' + classe;

    // Met en évidence les camps sélectionnés
    if (sourceSelectionnee === campConf.id || destinationSelectionnee === campConf.id) {
      boite.classList.add('selected');
    }

    // Remplit les données du camp
    noeud.querySelector('.camp-name').textContent = donneesCamp.nom || `Camp ${campConf.id}`;
    noeud.querySelector('.camp-soldiers').textContent = donneesCamp.nbSoldats ?? '?';
    noeud.querySelector('.camp-owner').textContent = nomProprietaire(donneesCamp);
    
    // Affiche les héros présents
    const heros = herosDansCamp(campConf.id);
    const moiPresent = heros.includes(etat.joueurs[JOUEUR_ID]?.pseudonyme);
    const zoneHeros = noeud.querySelector('.camp-hero');
    zoneHeros.textContent = heros.length ? '⚔ ' + heros.join(', ') : '';
    if (moiPresent) {
      zoneHeros.textContent += ' (vous)';
      zoneHeros.style.fontWeight = 'bold';
      zoneHeros.style.color = 'var(--accent-gold)';
    }
  }
}

// ─── GESTION DU MODE DE JEU ───────────────────────────────────────────────────

// Bascule entre le mode "envoi de soldats" et "déplacement du héros"
function definirMode(mode) {
  modeActuel = mode;
  reinitialiserSelection();
  document.getElementById('btn-mode-soldats').classList.toggle('active', mode === 'soldats');
  document.getElementById('btn-mode-hero').classList.toggle('active', mode === 'deplacement');
  document.getElementById('qty-row').style.display = mode === 'soldats' ? 'flex' : 'none';
  document.getElementById('action-label-src').textContent =
    mode === 'soldats' ? '1. CAMP SOURCE (votre camp)' : '1. CAMP ACTUEL DU HÉROS';
  document.getElementById('action-label-dst').textContent =
    mode === 'soldats' ? '2. CAMP DESTINATION' : '2. CAMP DESTINATION (voisin)';
  document.getElementById('btn-send').textContent =
    mode === 'soldats' ? '▶ ENVOYER SOLDATS' : '▶ DÉPLACER HÉROS';
}

// Demande un snapshot du moteur
function surSnapshot() {
  if (!socketWeb || socketWeb.readyState !== WebSocket.OPEN) {
    journal('Snapshot impossible: WebSocket fermée', 'err');
    return;
  }
  socketWeb.send(JSON.stringify({ type: 'Snapshot' }));
  journal('Demande de snapshot envoyée', 'ok');
}

// Demande au joueur de quitter la partie
function surQuitterPartie() {
  if (!socketWeb || socketWeb.readyState !== WebSocket.OPEN) {
    journal('Impossible de quitter: WebSocket fermée', 'err');
    return;
  }
  socketWeb.send(JSON.stringify({ type: 'SUPPRIMER' }));
  journal('Demande de départ envoyée', 'ok');
}

function surAjouterJoueur() {
  if (!socketWeb || socketWeb.readyState !== WebSocket.OPEN) {
    journal('Impossible d\'ajouter un joueur: WebSocket fermée', 'err');
    return;
  }
  socketWeb.send(JSON.stringify({ type: 'AJOUTER' }));
  journal('Demande d\'ajout de joueur envoyée', 'ok');
}

// Gère le clic sur un camp pour la sélection source/destination
function surClicCamp(idCamp) {
  const campActuel = etat.camps[idCamp];

  if (!sourceSelectionnee) {
    // Première sélection : source
    if (modeActuel === 'soldats') {
      const moiDansCamp = Object.values(etat.joueurs).find(
        j => j.id === JOUEUR_ID && j.campActuel === idCamp
      );
      if (!moiDansCamp) {
        journal(`Vous n'êtes pas dans le Camp ${idCamp}`, 'err');
        return;
      }
    } else {
      const moi = Object.values(etat.joueurs).find(j => j.id === JOUEUR_ID);
      if (!moi || moi.campActuel !== idCamp) {
        journal(`Votre héros n'est pas dans le Camp ${idCamp}`, 'err');
        return;
      }
    }

    sourceSelectionnee = idCamp;
    const afficheSrc = document.getElementById('src-display');
    afficheSrc.textContent = `${campActuel ? campActuel.nom : 'Camp ' + idCamp}${modeActuel === 'soldats' ? ' (' + campActuel.nbSoldats + ' soldats)' : ''}`;
    afficheSrc.className = 'selection-display active';

    // Initialise le curseur en mode soldats
    if (modeActuel === 'soldats' && campActuel) {
      const curseur = document.getElementById('qty-slider');
      curseur.max = campActuel.nbSoldats;
      curseur.value = Math.min(1, campActuel.nbSoldats);
      curseur.disabled = false;
      document.getElementById('qty-val').textContent = curseur.value;
    }
    journal(`Source : ${campActuel ? campActuel.nom : idCamp}`, 'info');

  } else if (!destinationSelectionnee) {
    // Deuxième sélection : destination
    if (idCamp === sourceSelectionnee) {
      reinitialiserSelection();
      return;
    }
    destinationSelectionnee = idCamp;
    const afficheDst = document.getElementById('dst-display');
    afficheDst.textContent = campActuel ? campActuel.nom : `Camp ${idCamp}`;
    afficheDst.className = 'selection-display active';
    document.getElementById('btn-send').disabled = false;
    journal(`Destination : ${campActuel ? campActuel.nom : idCamp}`, 'info');

  } else {
    // Troisième clic : réinitialise et recommence
    reinitialiserSelection();
    surClicCamp(idCamp);
    return;
  }

  afficherCarte();
}

// Réinitialise les sélections source/destination
function reinitialiserSelection() {
  sourceSelectionnee = null;
  destinationSelectionnee = null;
  document.getElementById('src-display').textContent = '—';
  document.getElementById('src-display').className = 'selection-display';
  document.getElementById('dst-display').textContent = '—';
  document.getElementById('dst-display').className = 'selection-display';
  const curseur = document.getElementById('qty-slider');
  curseur.disabled = true;
  curseur.value = 1;
  document.getElementById('qty-val').textContent = '1';
  document.getElementById('btn-send').disabled = true;
  afficherCarte();
}

// Le curseur synchronise simplement la quantité affichée.
document.getElementById('qty-slider').addEventListener('input', function() {
  document.getElementById('qty-val').textContent = this.value;
});

// Envoi de l'ordre au serveur.
document.getElementById('btn-send').addEventListener('click', () => {
  if (!sourceSelectionnee || !destinationSelectionnee || !socketWeb || socketWeb.readyState !== WebSocket.OPEN) return;

  // Construit le message selon le mode actif
  let message;
  if (modeActuel === 'soldats') {
    const quantite = parseInt(document.getElementById('qty-slider').value);
    message = {
      type: 'EnvoyerSoldats',
      campSourceID: sourceSelectionnee,
      campDestinationID: destinationSelectionnee,
      nombreSoldats: quantite
    };
    journal(`Envoi : Camp ${sourceSelectionnee} → Camp ${destinationSelectionnee} (${quantite} soldats)`, 'ok');
  } else {
    message = {
      type: 'DeplacerJoueur',
      campSourceID: sourceSelectionnee,
      campDestinationID: destinationSelectionnee
    };
    journal(`Déplacement héros : Camp ${sourceSelectionnee} → Camp ${destinationSelectionnee}`, 'ok');
  }

  // Envoie et réinitialise
  socketWeb.send(JSON.stringify(message));
  reinitialiserSelection();
});

document.getElementById('btn-reset').addEventListener('click', reinitialiserSelection);

// ─── AFFICHAGE DES JOUEURS ────────────────────────────────────────────────────

// Rafraîchit la liste des joueurs et leurs positions
function afficherJoueurs() {
  const conteneur = document.getElementById('players-list');
  conteneur.innerHTML = '';
  const triés = Object.values(etat.joueurs).sort((a, b) => a.id - b.id);
  for (const joueur of triés) {
    const camp = etat.camps[joueur.campActuel];
    const nomCamp = camp ? camp.nom : (joueur.elimine ? 'ÉLIMINÉ' : '—');
    const classeEquipe = joueur.equipe === 1 ? 'bleu' : 'rouge';
    const classeMort = (!joueur.vivant || joueur.elimine) ? ' dead' : '';
    const moi = etat.joueurs[JOUEUR_ID];
    const estMoi = joueur.id === JOUEUR_ID ? ' ★' : '';
    
    // Vérifie l'état du jeu pour les conditions de victoire/défaite
    const equipeAlliee = Object.values(etat.joueurs).filter(j => j.equipe === moi.equipe);
    const equipeAdverse = Object.values(etat.joueurs).filter(j => j.equipe !== moi.equipe);
    const alliesVivants = equipeAlliee.some(j => j.vivant && !j.elimine);
    const adversairesVivants = equipeAdverse.some(j => j.vivant && !j.elimine);

    const ligne = document.createElement('div');
    ligne.className = 'player-row';
    ligne.innerHTML = `
      <span class="player-name ${classeEquipe}${classeMort}">${joueur.pseudonyme}${estMoi}</span>
      <span class="player-loc">${nomCamp}</span>
      <dialog class="alert-dialog" ${(joueur.id === JOUEUR_ID && !joueur.vivant && alliesVivants) ? '' : 'hidden'}>
        <p>Votre héros a été éliminé !</p>
        <button class="dlg-close">Fermer</button>
      </dialog>
      <dialog class="alert-dialog" ${(joueur.id === JOUEUR_ID && !alliesVivants) ? '' : 'hidden'}>
        <p>Vous avez perdu la partie !</p>
        <button class="dlg-close">Fermer</button>
      </dialog>
      <dialog class="alert-dialog" ${(joueur.id === JOUEUR_ID && !adversairesVivants) ? '' : 'hidden'}>
        <p>Vous avez gagné la partie !</p>
        <button class="dlg-close">Fermer</button>
      </dialog>
    `;

    conteneur.appendChild(ligne);

    // Ouvre le bon dialog parmi les trois.
    const dialogs = ligne.querySelectorAll('dialog');
    dialogs.forEach(dlg => {
      dlg.querySelector('.dlg-close').addEventListener('click', () => {
        try { dlg.close(); } catch(e) {}
      });
      if (!dlg.hasAttribute('hidden')) {
        try {
          if (typeof dlg.showModal === 'function') dlg.showModal();
          else dlg.open = true;
        } catch(e) {
          dlg.setAttribute('open', '');
        }
      }
    });
  }
}

// Chargement initial de la configuration, puis ouverture de la WS.
async function initialiser() {
  try {
    // Récupère la config du serveur
    const reponse = await fetch('/api/config');
    journal('Chargement de la configuration…', 'info');
    if (!reponse.ok) throw new Error(`HTTP ${reponse.status}`);
    const brut = await reponse.json();

    const campsTableau = Array.isArray(brut.camps) ? brut.camps : Object.values(brut.camps || {});
    const joueursTableau = Array.isArray(brut.joueurs) ? brut.joueurs : Object.values(brut.joueurs || {});

    configuration = {
      ...brut,
      camps: campsTableau,
      joueurs: joueursTableau,
    };

    // Détermine l'équipe et l'affiche
    const monJoueur = configuration.joueurs.find(j => j.id === JOUEUR_ID);
    const badge = document.getElementById('player-badge');
    if (monJoueur && badge) {
      badge.className = 'player-badge ' + (monJoueur.equipe === 1 ? 'bleu' : 'rouge');
    }

    document.getElementById('site-info').textContent = `SITE ${configuration.siteID} | JOUEUR ${JOUEUR_ID}`;

    // Ajoute l'écouteur sur le bouton snapshot
    const snapshotBtn = document.getElementById('snapshot-btn');
    if (snapshotBtn) {
      snapshotBtn.addEventListener('click', surSnapshot);
    }

    // Ajoute l'écouteur sur le bouton pour quitter la partie
    const quitterBtn = document.getElementById('leave-game-btn');
    if (quitterBtn) {
      quitterBtn.addEventListener('click', surQuitterPartie);
    }

    const ajouterJoueurBtn = document.getElementById('add-player-btn');
    if (ajouterJoueurBtn) {
      ajouterJoueurBtn.addEventListener('click', surAjouterJoueur);
    }

    // Initialise l'état local avec les données du serveur
    for (const c of configuration.camps) {
      etat.camps[c.id] = { ...c, proprietaire: c.proprietaire ?? -1 };
    }
    for (const j of configuration.joueurs) {
      etat.joueurs[j.id] = {
        id: j.id,
        pseudonyme: j.pseudonyme ?? j.pseudo ?? `Joueur ${j.id}`,
        equipe: j.equipe,
        campActuel: j.campActuel,
        vivant: j.vivant ?? true,
        elimine: j.elimine ?? false,
      };
    }

    afficherCarte();
    afficherJoueurs();
    connecterWebSocket();
    journal('Jeu initialisé', 'ok');
    initialiserBoutonsSnapshot()
  } catch (erreur) {
    journal('Erreur initialisation : ' + erreur.message, 'err');
    setTimeout(initialiser, 2000);
  }
}

function initialiserBoutonsSnapshot() {
  const boutonLoad = document.getElementById('load-snapshot-btn');
  const inputSnapshot = document.getElementById('snapshot-file');

  if (!boutonLoad || !inputSnapshot) {
    console.warn('Boutons snapshot introuvables');
    return;
  }

  boutonLoad.addEventListener('click', async () => {
    console.log('CLICK load-snapshot-btn');
    journal('Clic sur Charger snapshot détecté', 'info');

    // Vérifie que la WebSocket est active
    if (!socketWeb || socketWeb.readyState !== WebSocket.OPEN) {
      journal('Chargement snapshot impossible: WebSocket fermée', 'err');
      return;
    }

    // Récupère le fichier sélectionné
    if (!inputSnapshot.files || inputSnapshot.files.length === 0) {
      journal('Choisis un fichier snapshot JSON avant de charger.', 'err');
      return;
    }

    try {
      // Parse le fichier JSON
      const contenu = await inputSnapshot.files[0].text();
      const snapshot = JSON.parse(contenu);

      if (!snapshot.etats_locaux || snapshot.etats_locaux.length === 0) {
        journal('Snapshot invalide: aucun état local trouvé.', 'err');
        return;
      }

      // Extrait l'état du jeu du snapshot
      const etatJeu = snapshot.etats_locaux[0].etat_jeu;
      if (!etatJeu || !etatJeu.camps || !etatJeu.joueurs) {
        journal('Snapshot invalide: état de jeu absent ou incomplet.', 'err');
        return;
      }

      console.log('LoadSnapshot envoyé:', {
        type: 'LoadSnapshot',
        snapshot: etatJeu
      });

      // Envoie au serveur
      socketWeb.send(JSON.stringify({
        type: 'LoadSnapshot',
        snapshot: etatJeu
      }));

      journal('Snapshot envoyé au serveur pour chargement global.', 'ok');
    } catch (err) {
      journal(`Erreur chargement snapshot: ${err.message}`, 'err');
    }
  });
}

// Lance le jeu !
initialiser();