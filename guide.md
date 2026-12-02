# Todo-list concrète du projet TAP (MUD en Go)

Voici un plan d'action **étape par étape**, avec des tâches atomiques (1-2h chacune) et des conseils pratiques. Coche chaque case au fur et à mesure.

---

## 🎯 PHASE 0 : Préparation (1 jour)

### Jour 1 : Comprendre et installer

- [x] **Tâche 1** : Relis le RFC 42TAP **entièrement** (protocol-rfc.html)
  - 💡 Conseil : surligne chaque commande (`CONNECT`, `LOOK`, `MOVE`...) et chaque event (`EVT ROOM...`)
  - 💡 Conseil : note sur papier le format exact de chaque message (ex: `OK connected`, `ERR 201 NAME_IN_USE`)

- [x] **Tâche 2** : Installe Go sur ta machine
  - Vérifie avec `go version`
  - 💡 Conseil : prends la dernière version stable

- [x] **Tâche 3** : Initialise le module Go
  - À la racine du projet : `go mod init tap` (ou le nom de ton groupe)
  - 💡 Conseil : ce fichier `go.mod` est obligatoire, il définit ton "module"

- [x] **Tâche 4** : Teste que Go fonctionne
  - Crée un `hello.go` qui affiche "Hello"
  - Lance avec `go run hello.go`
  - Supprime le fichier ensuite

- [x] **Tâche 5** : Lis le "Tour of Go" en entier (tour.golang.org)
  - 💡 Conseil : fais-le **en 2-3h**, c'est indispensable. Ne saute rien.
  - Concentre-toi sur : structs, interfaces, goroutines, channels, error handling

- [x] **Tâche 6** : Crée l'arborescence du projet
  ```
  cmd/server/main.go
  cmd/client/cli/main.go
  cmd/client/gui/main.go
  shared/structur.go
  data/world.yaml
  ```
  - 💡 Conseil : mets juste un `package main` avec `func main() {}` dans chaque `main.go`
  - 💡 Conseil : `shared/` aura `package shared`

- [x] **Tâche 7** : Vérifie que tout compile
  - `go build ./...` doit réussir sans erreur

✅ **Checkpoint** : tu as un squelette vide qui compile. Passe à la phase 1.

---

## 🎯 PHASE 1 : Le protocole partagé (2 jours)

### Jour 2 : Définir les structures de données

- [x] **Tâche 8** : Dans `shared/structur.go`, crée les structs pour les **commandes**
  - Une struct `Command` avec : `Name string`, `Args []string`
  - 💡 Conseil : toutes les commandes du client seront parsées dans cette struct

- [x] **Tâche 9** : Crée les structs pour les **réponses**
  - Une struct `Response` avec : `Success bool`, `Code int`, `Message string`, `Data interface{}`
  - 💡 Conseil : `Data` sera utilisé pour le JSON (room, inventory, etc.)

- [x] **Tâche 10** : Crée les structs pour les **events**
  - Une struct `Event` avec : `Type string`, `SubType string`, `Data string`
  - Exemple : pour `EVT ROOM PRESENCE ENTER alice` → Type="ROOM", SubType="PRESENCE ENTER", Data="alice"

- [x] **Tâche 11** : Crée une constante pour tous les codes d'erreur
  - `ErrNameInUse = 201`
  - `ErrNoExit = 301`
  - `ErrItemNotFound = 404`
  - ... (tous ceux du RFC)
  - 💡 Conseil : mets-les dans un fichier `shared/errors.go`

✅ **Checkpoint** : tu as défini toutes les structures. Rien ne tourne encore, mais c'est normal.

### Jour 3 : Le parser de protocole

- [x] **Tâche 12** : Écris une fonction `ParseCommand(line string) (*Command, error)`
  - Elle prend une ligne comme `"MOVE north"` et renvoie `Command{Name: "MOVE", Args: ["north"]}`
  - 💡 Conseil : utilise `strings.Fields(line)` pour découper
  - 💡 Conseil : mets le nom en majuscules avec `strings.ToUpper`

- [x] **Tâche 13** : Écris une fonction `FormatResponse(resp *Response) string`
  - Elle renvoie `"OK connected"` ou `"ERR 201 NAME_IN_USE"`
  - 💡 Conseil : utilise `fmt.Sprintf`

- [ ] **Tâche 14** : Écris une fonction `FormatEvent(evt *Event) string`
  - Elle renvoie `"EVT ROOM PRESENCE ENTER alice"`

- [ ] **Tâche 15** : Écris des **tests unitaires** pour ces 3 fonctions
  - Crée `shared/protocol_test.go`
  - Teste au moins 5 cas par fonction (cas normaux + cas d'erreur)
  - 💡 Conseil : `go test ./shared/...` pour lancer les tests
  - 💡 Conseil : c'est **CRUCIAL**, un parser buggy = tout le projet bug

- [ ] **Tâche 16** : Gère les cas particuliers du parser
  - `CHAT ROOM Hello world` → Args doit être `["ROOM", "Hello world"]` (pas `["Hello", "world"]`)
  - 💡 Conseil : pour CHAT, le 1er arg est le scope, le reste est le message → utilise `strings.SplitN(line, " ", 3)`

✅ **Checkpoint** : ton parser fonctionne parfaitement, testé. Passe à la phase 2.

---

## 🎯 PHASE 2 : Le serveur minimal (3 jours)

### Jour 4 : Écoute TCP

- [ ] **Tâche 17** : Dans `cmd/server/main.go`, crée un listener TCP
  - Utilise `net.Listen("tcp", ":8080")`
  - 💡 Conseil : le port 8080 est un bon choix par défaut
  - 💡 Conseil : gère l'erreur si le port est déjà utilisé

- [ ] **Tâche 18** : Accepte UNE connexion
  - `conn, err := listener.Accept()`
  - Envoie le greeting : `OK hello proto=1\n`
  - 💡 Conseil : utilise `conn.Write([]byte("OK hello proto=1\n"))`

- [ ] **Tâche 19** : Teste avec `nc` (netcat)
  - Dans un terminal : `nc localhost 8080`
  - Tu dois voir `OK hello proto=1`
  - 💡 Conseil : **ne passe pas à la suite tant que ça ne marche pas**

- [ ] **Tâche 20** : Lis une ligne depuis le client
  - Utilise `bufio.NewScanner(conn)` puis `scanner.Scan()` et `scanner.Text()`
  - 💡 Conseil : **TOUJOURS utiliser un Scanner**, jamais `Read()` brut (sinon problème de buffering TCP)

- [ ] **Tâche 21** : Parse la ligne et réponds
  - Si `CONNECT alice` → réponds `OK connected`
  - Sinon → réponds `ERR 900 CONNECTION_FAILED`

✅ **Checkpoint** : tu peux te connecter avec netcat et faire un CONNECT.

### Jour 5 : Multi-clients (goroutines)

- [ ] **Tâche 22** : Transforme le serveur pour accepter **plusieurs** clients
  - Boucle infinie autour de `listener.Accept()`
  - Pour chaque connexion, lance une goroutine : `go handleClient(conn)`
  - 💡 Conseil : c'est LE moment clé où tu utilises `go`

- [ ] **Tâche 23** : Crée une struct `Player`
  - Champs : `Username string`, `Conn net.Conn`, `RoomID string`, `Inventory []string`
  - 💡 Conseil : cette struct représente un joueur connecté

- [ ] **Tâche 24** : Stocke les joueurs dans une map globale
  - `var players = make(map[string]*Player)`
  - 💡 Conseil : **ATTENTION** → cette map sera partagée entre goroutines, il faudra un mutex plus tard

- [ ] **Tâche 25** : Gère la déconnexion propre
  - `defer conn.Close()` au début de `handleClient`
  - Quand le scanner renvoie false, le client s'est déconnecté → supprime-le de la map
  - 💡 Conseil : utilise `defer` pour **toujours** fermer la connexion, même en cas d'erreur

- [ ] **Tâche 26** : Teste avec 2 terminaux `nc`
  - Connecte-toi avec `alice` puis `bob`
  - Vérifie que les 2 peuvent envoyer des commandes

✅ **Checkpoint** : plusieurs clients peuvent se connecter en même temps.

### Jour 6 : Les commandes de base

- [ ] **Tâche 27** : Implémente `CONNECT` complètement
  - Vérifie que le nom n'est pas déjà pris → sinon `ERR 201 NAME_IN_USE`
  - Stocke le joueur dans la map
  - 💡 Conseil : valide le nom (pas d'espaces, pas vide, max 20 caractères)

- [ ] **Tâche 28** : Crée un monde minimal **hardcodé** (pas encore de YAML)
  - Juste 2 rooms : `loc.square` et `loc.tavern`
  - `loc.square` a un exit `north` vers `loc.tavern`
  - 💡 Conseil : utilise des structs simples pour l'instant

- [ ] **Tâche 29** : Implémente `LOOK`
  - Renvoie le JSON de la room courante
  - 💡 Conseil : utilise `json.Marshal` pour convertir ta struct en JSON
  - 💡 Conseil : pour l'instant, `players`, `items`, `npcs` peuvent être des tableaux vides

- [ ] **Tâche 30** : Implémente `MOVE`
  - Vérifie que la direction existe dans les exits de la room
  - Sinon → `ERR 301 NO_EXIT`
  - Met à jour la room du joueur
  - Renvoie `OK room=loc.tavern`

- [ ] **Tâche 31** : Implémente `QUIT`
  - Renvoie `OK bye`
  - Ferme la connexion
  - Supprime le joueur de la map

- [ ] **Tâche 32** : Crée un **dispatcher** de commandes
  - Une fonction `handleCommand(player *Player, cmd *Command) string`
  - Un `switch cmd.Name` qui appelle la bonne fonction
  - 💡 Conseil : c'est plus propre que des if/else partout

✅ **Checkpoint** : tu peux te connecter, faire LOOK, MOVE entre 2 rooms, et QUIT.

---

## 🎯 PHASE 3 : Les events et le broadcast (2 jours)

### Jour 7 : Les events de présence

- [ ] **Tâche 33** : Ajoute un **mutex** sur la map des joueurs
  - `var playersMutex sync.RWMutex`
  - 💡 Conseil : `RLock()` pour lire, `Lock()` pour écrire
  - 💡 Conseil : **toujours** `defer mutex.Unlock()` après un Lock

- [ ] **Tâche 34** : Quand un joueur entre dans une room, broadcast `EVT ROOM PRESENCE ENTER`
  - Envoie à **tous les autres joueurs de la room**
  - 💡 Conseil : parcours la map des joueurs, filtre ceux dans la même room

- [ ] **Tâque 35** : Quand un joueur quitte une room, broadcast `EVT ROOM PRESENCE LEAVE`
  - À tous les autres joueurs de l'ancienne room

- [ ] **Tâche 36** : Quand un joueur se déconnecte, broadcast `LEAVE` + supprime-le
  - 💡 Conseil : fais-le dans le `defer` de `handleClient`

- [ ] **Tâche 37** : Teste avec 2 clients `nc`
  - Alice fait LOOK → elle voit Bob dans la liste
  - Bob fait MOVE → Alice reçoit `EVT ROOM PRESENCE LEAVE bob`
  - 💡 Conseil : c'est **magique** quand ça marche pour la première fois 🎉

✅ **Checkpoint** : les joueurs voient les entrées/sorties en temps réel.

### Jour 8 : Le chat

- [ ] **Tâche 38** : Implémente `CHAT ROOM`
  - Envoie `EVT ROOM CHAT alice Hello` à tous les joueurs de la room
  - 💡 Conseil : l'expéditeur reçoit aussi son propre message (ou pas, à toi de décider)

- [ ] **Tâche 39** : Implémente `CHAT GLOBAL`
  - Envoie `EVT GLOBAL CHAT alice Hello` à **tous les joueurs connectés**

- [ ] **Tâche 40** : Implémente `WHO`
  - Renvoie `OK {"room":["alice","bob"],"server":5}`
  - 💡 Conseil : compte les joueurs dans la room + total sur le serveur

✅ **Checkpoint** : tu peux chatter entre 2 clients.

---

## 🎯 PHASE 4 : Le monde YAML (2 jours)

### Jour 9 : Chargement du monde

- [ ] **Tâche 41** : Choisis une lib YAML pour Go
  - 💡 Conseil : `gopkg.in/yaml.v3` est la plus simple
  - Ajoute-la : `go get gopkg.in/yaml.v3`

- [ ] **Tâche 42** : Crée ton fichier `data/world.yaml`
  - Au moins 8 rooms formant une boucle
  - Au moins 3 NPCs (dialogue, quest, enemy)
  - Au moins 4 items
  - 💡 Conseil : dessine ta carte sur papier AVANT de coder

- [ ] **Tâche 43** : Crée les structs pour charger le YAML
  - `World`, `Room`, `NPC`, `Item`
  - 💡 Conseil : utilise des tags YAML : `` Name string `yaml:"name"` ``

- [ ] **Tâche 44** : Écris une fonction `LoadWorld(path string) (*World, error)`
  - Lit le fichier, parse le YAML, renvoie la struct
  - 💡 Conseil : `os.ReadFile` + `yaml.Unmarshal`

- [ ] **Tâche 45** : Valide le monde au chargement
  - Vérifie que tous les exits pointent vers des rooms existantes
  - Vérifie que les NPCs référencés existent
  - 💡 Conseil : `log.Fatal` si le monde est invalide (le serveur ne doit pas démarrer)

✅ **Checkpoint** : ton monde se charge et est valide.

### Jour 10 : Items et NPCs

- [ ] **Tâche 46** : Implémente un système d'**items uniques**
  - Chaque item a un ID unique (ex: `item.herbs_1`, `item.herbs_2`)
  - Un item est soit dans une room, soit dans un inventaire
  - 💡 Conseil : utilise une map globale `items map[string]*Item`
  - 💡 Conseil : **jamais** de duplication ! TAKE = déplacer l'ID

- [ ] **Tâche 47** : Implémente `TAKE`
  - Cherche l'item dans la room (par ID ou par nom)
  - Le déplace dans l'inventaire du joueur
  - Renvoie `OK taken=item.herbs_1`
  - 💡 Conseil : supporte les noms multi-mots : `TAKE healing potion`

- [ ] **Tâche 48** : Implémente `DROP`
  - Vérifie que l'item est dans l'inventaire → sinon `ERR 404 ITEM_NOT_IN_INVENTORY`
  - Le déplace dans la room
  - Renvoie `OK dropped=item.herbs_1`

- [ ] **Tâche 49** : Implémente `INVENTORY`
  - Renvoie `OK ["item.herbs_1","item.bread_2"]`

- [ ] **Tâche 50** : Implémente `TALK`
  - Cherche le NPC dans la room
  - Renvoie une ligne de dialogue aléatoire (ou la suivante dans la liste)
  - 💡 Conseil : stocke un compteur de dialogue par joueur+NPC

✅ **Checkpoint** : items, inventaire, NPCs fonctionnent.

---

## 🎯 PHASE 5 : Combat et quêtes (3 jours)

### Jour 11 : Système de combat

- [ ] **Tâche 51** : Ajoute des HP aux joueurs
  - Champ `HP int`, `MaxHP int` dans la struct Player
  - Initialement 100/100

- [ ] **Tâche 52** : Implémente `STATUS`
  - Renvoie `OK {"hp":80,"max_hp":100,"status":"healthy"}`
  - 💡 Conseil : status = "healthy" / "wounded" / "critical" / "dead"

- [ ] **Tâche 53** : Implémente `ATTACK`
  - Vérifie que le NPC est hostile → sinon `ERR 405 NPC_NOT_HOSTILE`
  - Calcule les dégâts (formule simple : `5 + rand(10)`)
  - Diminue les HP du NPC
  - Renvoie `OK {"attacker_hp":80,"target_hp":15,"damage":10,"status":"combat"}`

- [ ] **Tâche 54** : Gère la mort du NPC
  - Si HP ≤ 0 → le NPC disparaît de la room
  - Broadcast un event (tu inventes le format)
  - 💡 Conseil : documente ton choix dans le README

- [ ] **Tâche 55** : Gère la mort du joueur
  - Si HP ≤ 0 → respawn à la room de départ avec 50 HP
  - 💡 Conseil : documente ton choix dans le README

- [ ] **Tâche 56** : Ajoute la contre-attaque
  - Après l'attaque du joueur, le NPC riposte
  - 💡 Conseil : c'est ton "tour-based combat" minimal

✅ **Checkpoint** : combat fonctionnel, même basique.

### Jours 12-13 : Système de quêtes

- [ ] **Tâche 57** : Définis 2 quêtes dans ton YAML
  - Ex: "fetch 3 herbs" et "defeat the goblin"

- [ ] **Tâche 58** : Crée une struct `Quest` avec : `ID`, `Description`, `Status`, `Progress`

- [ ] **Tâche 59** : Implémente `QUEST`
  - Renvoie les infos de la quête disponible auprès du NPC
  - Si pas de quête → `ERR 406 NO_QUEST_AVAILABLE`

- [ ] **Tâque 60** : Implémente `QUESTS`
  - Renvoie la liste des quêtes du joueur avec leur progression

- [ ] **Tâche 61** : Implémente la validation des quêtes
  - Quand le joueur prend un item → vérifie si ça fait progresser une quête
  - Quand le joueur tue un NPC → idem
  - 💡 Conseil : hook ces vérifications dans TAKE et ATTACK

- [ ] **Tâche 62** : Gère les récompenses
  - Quand une quête est complète → donne un item ou des HP
  - 💡 Conseil : documente ton système dans le README

✅ **Checkpoint** : 2 quêtes fonctionnelles.

---

## 🎯 PHASE 6 : Groupes (1 jour)

### Jour 14 : Système de groupes

- [ ] **Tâche 63** : Crée une struct `Group` avec : `ID`, `Members []string`, `Leader string`

- [ ] **Tâche 64** : Implémente `GROUP CREATE`
  - Crée un groupe avec le joueur comme leader
  - Renvoie `OK group=group_1`

- [ ] **Tâche 65** : Implémente `GROUP INVITE`
  - Envoie `EVT GROUP INVITE <leader>` au joueur invité

- [ ] **Tâche 66** : Implémente `GROUP JOIN`
  - Ajoute le joueur au groupe
  - Broadcast `EVT GROUP JOIN` aux membres

- [ ] **Tâche 67** : Implémente `GROUP LEAVE`
  - Retire le joueur du groupe
  - Broadcast `EVT GROUP LEAVE`

- [ ] **Tâche 68** : Implémente `CHAT GROUP`
  - Envoie `EVT GROUP CHAT alice Hello` aux membres du groupe

✅ **Checkpoint** : groupes fonctionnels.

---

## 🎯 PHASE 7 : Client CLI (2 jours)

### Jour 15 : Client CLI de base

- [ ] **Tâche 69** : Dans `cmd/client/cli/main.go`, connecte-toi au serveur
  - `net.Dial("tcp", "localhost:8080")`
  - Reçois le greeting `OK hello proto=1`

- [ ] **Tâche 70** : Envoie `CONNECT alice`
  - Reçois `OK connected`

- [ ] **Tâche 71** : Boucle principale : lit stdin et envoie au serveur
  - `bufio.NewScanner(os.Stdin)` pour lire les commandes
  - Envoie la ligne au serveur
  - Affiche la réponse

- [ ] **Tâche 72** : Ajoute une goroutine pour recevoir les events
  - `go func() { ... scanner sur la conn ... }()`
  - Affiche les events au fur et à mesure
  - 💡 Conseil : **c'est le point délicat** : 2 goroutines écrivent sur stdout

- [ ] **Tâche 73** : Synchronise l'affichage
  - Utilise un `sync.Mutex` pour protéger `fmt.Println`
  - 💡 Conseil : sinon les messages se mélangent à l'écran

- [ ] **Tâche 74** : Teste avec 2 CLI + 1 serveur
  - 3 terminaux : `go run cmd/server`, `go run cmd/client/cli`, `go run cmd/client/cli`
  - Vérifie que tout fonctionne

✅ **Checkpoint** : client CLI fonctionnel.

### Jour 16 : Améliorations CLI

- [ ] **Tâche 75** : Améliore l'affichage
  - Affiche les events avec des couleurs (lib `github.com/fatih/color`)
  - Formate le JSON de LOOK joliment

- [ ] **Tâche 76** : Ajoute une commande `/help` locale
  - Affiche la liste des commandes disponibles
  - 💡 Conseil : cette commande n'est pas envoyée au serveur

- [ ] **Tâche 77** : Gère la déconnexion propre
  - Si le serveur coupe → affiche "Connection lost" et quitte

✅ **Checkpoint** : CLI confortable à utiliser.

---

## 🎯 PHASE 8 : Client GUI (3 jours)

### Jour 17 : Setup GUI

- [ ] **Tâche 78** : Choisis ton toolkit
  - 💡 Conseil : **Fyne** est le plus simple pour débutant (`fyne.io/fyne/v2`)
  - Alternatives : Gio, Qt (via binding), web-based

- [ ] **Tâche 79** : Installe Fyne et ses dépendances
  - `go get fyne.io/fyne/v2`
  - 💡 Conseil : sur Linux, il faut des libs système (voir doc Fyne)

- [ ] **Tâche 80** : Crée une fenêtre basique
  - Une fenêtre 800x600 avec un label "Hello"
  - 💡 Conseil : suis le tutorial Fyne officiel

- [ ] **Tâche 81** : Réutilise la logique du CLI
  - 💡 Conseil : **NE RÉÉCRIS PAS** la connexion TCP
  - Crée un package `client/core` avec la logique partagée (connexion, parsing, etc.)
  - Le CLI et le GUI utilisent ce package

✅ **Checkpoint** : fenêtre GUI qui s'ouvre.

### Jours 18-19 : Interface GUI

- [ ] **Tâche 82** : Crée le layout principal
  - Zone room (haut gauche)
  - Zone inventory (haut droite)
  - Zone chat (bas)
  - Zone actions (boutons)

- [ ] **Tâche 83** : Affiche la room
  - Nom, description, exits, joueurs, items, NPCs
  - Se met à jour après chaque LOOK

- [ ] **Tâche 84** : Ajoute des boutons pour MOVE
  - Boutons "North", "South", "East", "West" (selon les exits)
  - 💡 Conseil : grise les boutons si pas d'exit

- [ ] **Tâche 85** : Affiche l'inventaire
  - Liste des items avec boutons TAKE/DROP

- [ ] **Tâche 86** : Affiche le chat
  - Sépare GLOBAL / ROOM / GROUP dans des onglets ou zones
  - Input pour envoyer un message

- [ ] **Tâche 87** : Affiche les counters
  - Nombre de joueurs dans la room
  - Nombre total sur le serveur

- [ ] **Tâche 88** : Gère les events en temps réel
  - Quand un event arrive → met à jour l'UI
  - 💡 Conseil : **attention** : les updates UI doivent se faire dans la goroutine principale de Fyne
  - Utilise les channels pour communiquer

✅ **Checkpoint** : GUI complet et fonctionnel.

---

## 🎯 PHASE 9 : Logging et robustesse (2 jours)

### Jour 20 : Logging structuré

- [ ] **Tâche 89** : Choisis une lib de logging
  - 💡 Conseil : `log/slog` (stdlib depuis Go 1.21) ou `go.uber.org/zap`

- [ ] **Tâche 90** : Log les connexions/déconnexions
  - Timestamp + IP + username

- [ ] **Tâche 91** : Log toutes les commandes reçues
  - Username + commande + paramètres

- [ ] **Tâche 92** : Log toutes les réponses envoyées
  - Username + réponse + code erreur si applicable

- [ ] **Tâche 93** : Log les changements d'état du monde
  - Item pris/dropped, NPC tué, quête progressée

- [ ] **Tâche 94** : Format JSON pour les logs
  - 💡 Conseil : `slog` le fait nativement

- [ ] **Tâche 95** : Ajoute des niveaux de log
  - INFO, WARN, ERROR
  - 💡 Conseil : WARN pour les commandes invalides, ERROR pour les crashs

### Jour 21 : Détection d'abus et robustesse

- [ ] **Tâche 96** : Détecte le command flooding
  - Compte les commandes par seconde par joueur
  - Si > 10/sec → WARN + kick temporaire
  - 💡 Conseil : utilise une map avec timestamp des dernières commandes

- [ ] **Tâche 97** : Limite la taille des messages
  - Max 1024 bytes par ligne
  - Sinon → `ERR 900` + ferme la connexion

- [ ] **Tâche 98** : Gère les déconnexions brutales
  - Si `conn.Write` échoue → supprime le joueur proprement
  - 💡 Conseil : ne panique jamais, log et continue

- [ ] **Tâche 99** : Graceful shutdown
  - Capture `SIGINT` (Ctrl+C)
  - Ferme toutes les connexions proprement
  - 💡 Conseil : `signal.Notify` + channel

✅ **Checkpoint** : serveur robuste et loggé.

---

## 🎯 PHASE 10 : Makefile et README (1 jour)

### Jour 22 : Build system

- [ ] **Tâche 100** : Crée le `Makefile`
  - Cibles : `build`, `run-server`, `run-client`, `run-client-gui`, `test`, `lint`, `clean`
  - 💡 Conseil : `go build -o bin/server ./cmd/server`

- [ ] **Tâche 101** : Teste toutes les cibles
  - `make build` doit compiler
  - `make test` doit lancer les tests
  - `make lint` doit utiliser `golangci-lint`

### Jour 22 : README

- [ ] **Tâche 102** : Première ligne en italique
  - `*This project has been created as part of the 42 curriculum by login1, login2*`

- [ ] **Tâche 103** : Section Description
  - Explique le projet en 2-3 paragraphes

- [ ] **Tâche 104** : Section Instructions
  - Comment installer, compiler, lancer

- [ ] **Tâche 105** : Section Architecture
  - Schéma de ton serveur (goroutines, channels, mutex)
  - 💡 Conseil : fais un schéma ASCII ou utilise draw.io

- [ ] **Tâche 106** : Section Protocol Implementation
  - Liste toutes les déviations du RFC et justifie-les

- [ ] **Tâche 107** : Section Combat System
  - Formules de dégâts, initiative, commandes supplémentaires

- [ ] **Tâche 108** : Section Quest System
  - Mécaniques de progression, validation, récompenses

- [ ] **Tâche 109** : Section World Design
  - Carte (ASCII ou image), NPCs, items, boucles

- [ ] **Tâche 110** : Section Server Logging
  - Format, destinations, détection d'abus

- [ ] **Tâche 111** : Section Group Contributions
  - Qui a fait quoi (sois honnête)

- [ ] **Tâche 112** : Section Building and Running
  - Commandes Makefile détaillées

- [ ] **Tâche 113** : Section Testing
  - Comment tester le multijoueur, combat, quêtes

- [ ] **Tâche 114** : Section Resources
  - Liens vers docs Go, RFC, tutoriels
  - Description de l'usage de l'IA

✅ **Checkpoint** : README complet.

---

## 🎯 PHASE 11 : Tests finaux et polish (2 jours)

### Jour 23 : Tests complets

- [ ] **Tâche 115** : Teste tous les cas limites
  - 2 joueurs prennent le même item en même temps
  - Un joueur se déconnecte pendant un combat
  - Commandes malformées (`MOVE`, `TAKE`, `CONNECT` sans args)
  - Noms d'items avec espaces
  - Très longs messages

- [ ] **Tâche 116** : Teste avec les 2 clients (CLI + GUI)
  - Vérifie qu'ils sont interchangeables
  - 💡 Conseil : c'est une exigence du sujet

- [ ] **Tâche 117** : Teste la détection d'abus
  - Envoie 100 commandes/sec → le serveur doit survivre

### Jour 24 : Polish

- [ ] **Tâche 118** : Relis ton README
  - Fait-le relire par quelqu'un qui ne connaît pas le projet

- [ ] **Tâche 119** : Vérifie que tout compile proprement
  - `go build ./...`
  - `go vet ./...`
  - `golangci-lint run`

- [ ] **Tâche 120** : Commit final
  - Message clair : "Final submission"
  - Push sur le repo

✅ **Checkpoint** : projet prêt à rendre 🎉

---

## 📊 Récapitulatif du temps

| Phase | Jours | Complexité |
|-------|-------|------------|
| 0. Préparation | 1 | ⭐ |
| 1. Protocole | 2 | ⭐⭐ |
| 2. Serveur minimal | 3 | ⭐⭐⭐ |
| 3. Events/broadcast | 2 | ⭐⭐⭐⭐ |
| 4. Monde YAML | 2 | ⭐⭐ |
| 5. Combat/quêtes | 3 | ⭐⭐⭐⭐ |
| 6. Groupes | 1 | ⭐⭐ |
| 7. Client CLI | 2 | ⭐⭐ |
| 8. Client GUI | 3 | ⭐⭐⭐⭐ |
| 9. Logging | 2 | ⭐⭐⭐ |
| 10. Makefile/README | 1 | ⭐ |
| 11. Tests/polish | 2 | ⭐⭐ |
| **TOTAL** | **~24 jours** | |

💡 Conseil : si vous êtes 2, divisez-toi ainsi :
- **Toi** : serveur + CLI + combat + quêtes + logging
- **Ton binôme** : GUI + world design + groupes + README

---

## 🚨 Les 5 pièges mortels à éviter

1. **Ne pas utiliser de Scanner TCP** → commandes coupées = bugs incompréhensibles
2. **Oublier les mutex** → crash "concurrent map writes"
3. **Bloquer la goroutine principale** → serveur qui ne répond plus
4. **Ne pas tester avec 2 clients dès le début** → tu découvres les bugs de concurrence trop tard
5. **Coder le GUI trop tôt** → commence par le CLI, c'est plus simple à debugger
