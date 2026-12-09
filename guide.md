# 📘 Guide personnalisé — TAP : Serveur + CLI Bubble Tea (sans World Design)

Périmètre **strictement** :
- ✅ Serveur (protocole, commandes, combat, quêtes, groupes, logging)
- ✅ Client CLI Bubble Tea
- ✅ **Chargement + validation** du YAML fourni par ton binôme
- ❌ Pas de GUI
- ❌ **Pas de world design** : tu ne crées ni rooms, ni NPCs, ni items, ni quêtes dans le YAML

> ⚠️ **Coordination critique** : ton binôme définit le **schéma YAML** (noms de champs, structure des quêtes, IDs). Tu dois **t'en servir tel quel** pour tes structs. **Ne code pas tes structs avant qu'il ait figé le format** — sinon rien ne chargera.

---

## 🎯 PHASE 0 : Préparation (1 jour + coordination)

- [x] **Tâche 1** : RFC lu
- [x] **Tâche 2** : Go + `golangci-lint` installés
- [x] **Tâche 3** : `go mod init tap`
- [x] **Tâche 4** : Tour of Go
- [x] **Tâche 5** : Arborescence (variante `cmd/server/pkg/`)
- [x] **Tâche 6** : `go build ./...` passe
- [ ] **Tâche 7** : Bubble Tea + Lipgloss + Bubbles installés
  ```
  go get github.com/charmbracelet/bubbletea
  go get github.com/charmbracelet/lipgloss
  go get github.com/charmbracelet/bubbles
  ```
- [ ] **Tâche 8** : **Sync schéma YAML avec ton binôme**
  - Il te fournit un **exemple** de `world.yaml`
  - Vous figez : noms de champs, IDs des rooms, format des quêtes, format des items
  - 💡 Sans ça, tes structs YAML seront incompatibles → monde vide au chargement

---

## 🎯 PHASE 1 : Protocole partagé (2 jours)

- [x] **Tâche 9** : `Command{Name, Args}`
- [x] **Tâche 10** : `Response{Success, Code, Message, Data}`
- [x] **Tâche 11** : `Event{Type, SubType, Data}`
- [x] **Tâche 12** : `shared/errors.go` (codes du RFC)
- [x] **Tâche 13** : `ParseCommand` (`SplitN(…, 3)` ✅)
- [x] **Tâche 14** : `FormatResponse`
- [x] **Tâche 15** : `FormatEvent`
- [ ] **Tâche 16** : `shared/protocol_test.go` (5 cas par fonction)

---

## 🎯 PHASE 2 : Serveur TCP minimal (3 jours)

- [x] **Tâche 17** : Listener + `shared.PORT`
- [x] **Tâche 18** : Greeting `OK hello proto=1`
- [x] **Tâche 19** : Test `nc`
- [x] **Tâche 20** : `bufio.Scanner`
- [x] **Tâche 21** : `go s.clientHandler(conn)`
- [x] **Tâche 22** : Struct `Player`
- [x] **Tâche 23** : Maps + `RWMutex`
- [x] **Tâche 24** : `defer conn.Close()`
- [x] **Tâche 25** : 2 `nc` testés
- [x] **Tâche 26** : `CONNECT` via `tryRegisterPlayer` ✅
- [~] **Tâche 27** : `LOOK` — **double `RLock`** (à fusionner)
- [~] **Tâche 28** : `MOVE` — `sendEvent` cassé + debug oublié
- [~] **Tâche 29** : `QUIT` — **3 bugs** (deadlock, `sendOK` sous verrou, broadcast manquant)
- [x] **Tâche 30** : dispatcher `handleCommand`

---

## 🎯 PHASE 3 : Mutex + events (2 jours) 🔴 **BLOQUANT**

Pattern **universel** à appliquer partout :
```
1. Lock court → mutation (via helper)
2. Unlock
3. RLock court → collecter []*Player destinataires
4. RUnlock
5. sendOK / sendEvent au demandeur
6. pour chaque target → sendEvent(target.Conn, ...)
```

- [x] **Tâche 31** : `tryRegisterPlayer` helper ✅
- [x] **Tâche 32** : `unregisterPlayer(conn) (username, roomID string)` — **à créer**
- [x] **Tâche 33** : `send*` hors verrou — ✅ partout **sauf** `handleQuit`
- [x] **Tâche 34** : `defer Unlock` uniquement dans helpers — ✅ `tryRegisterPlayer` · ❌ `handleQuit`
- [!] **Tâche 35** : `EVT ROOM PRESENCE ENTER` dans `handleConnect` — **absent**
- [x] **Tâche 36** : `EVT ROOM PRESENCE LEAVE/ENTER` dans `handleMove` — **cassé** (voir plus bas)
- [x] **Tâche 37** : `EVT ROOM PRESENCE LEAVE` dans `handleQuit`
- [x] **Tâche 38** : `sendEvent` — **cassé**, signature inadaptée
  ```go
  // À réécrire :
  func (s *Server) sendEvent(conn net.Conn, eventType, subType, data string) {
      evt := shared.Event{Type: eventType, SubType: subType, Data: data}
      fmt.Fprint(conn, shared.FormatEvent(&evt))
  }
  ```
- [x] **Tâche 39** : Test 2 `nc` — broadcast Alice → Bob

### 🔴 Les 4 corrections obligatoires

1. **Réécrire `sendEvent`** (5 lignes)
2. **Corriger la fin de `handleMove`** : `[]*Player`, `target.Conn`, `player.Username`, deux boucles, retirer `fmt.Println`
3. **Refactorer `handleQuit`** avec `unregisterPlayer` (helper) + `sendOK` hors verrou + broadcast `LEAVE`
4. **Ajouter `PRESENCE ENTER` dans `handleConnect`** (à `loc.square`, sauf self)

---

## 🎯 PHASE 4 : Consommation du monde YAML (fourni) (2 jours)

⚠️ **Ici tu ne crées rien.** Ton binôme te livre `world.yaml` + son schéma. Tu **charges**, **valides**, et **consommes**.

### Jour 9 : Chargement + validation

- [ ] **Tâche 40** : `go get gopkg.in/yaml.v3`
- [ ] **Tâche 41** : Structs `World`, `Room`, `NPC`, `Item`, `QuestData` avec tags YAML
  - 💡 **Reprends exactement** les noms de champs du YAML de ton binôme
  - 💡 `yaml:"name"`, `yaml:"exits"`, `yaml:"dialogue"`, etc.
- [ ] **Tâche 42** : `LoadWorld(path) (*World, error)` — `os.ReadFile` + `yaml.Unmarshal`
- [ ] **Tâche 43** : **Validation au chargement** :
  - Tous les `exits` pointent vers des rooms existantes
  - Tous les `NPCs` référencés existent dans `npcs`
  - Tous les `items` référencés existent dans `items`
  - Toutes les `quests` référencées existent
  - Sinon → `log.Fatal` (le serveur ne démarre pas avec un monde cassé)
- [ ] **Tâche 44** : Test de chargement
  - `go run ./cmd/server` doit charger le YAML sans erreur
  - Si erreur → **c'est ton binôme qui corrige son YAML**, pas toi

### Jour 10 : Items dynamiques (logique serveur)

- [ ] **Tâche 45** : `items map[string]*Item` — **chaque item a un ID unique**
  - 💡 **Pas de duplication** : `TAKE` = déplacer l'ID, pas copier
- [ ] **Tâche 46** : `TAKE` — cherche par ID **ou** nom d'affichage (multi-mots : `TAKE healing potion`)
- [ ] **Tâche 47** : `DROP` — vérifie l'inventaire, sinon `ERR 404 ITEM_NOT_IN_INVENTORY`
- [ ] **Tâche 48** : `INVENTORY` — `OK ["item.herbs", "item.bread"]`
- [ ] **Tâche 49** : `TALK` — dialogue NPC (rotation dans la liste `dialogue` du YAML)

✅ **Checkpoint** : items uniques, inventaire, NPCs fonctionnent avec le YAML de ton binôme.

---

## 🎯 PHASE 5 : Combat + Quêtes (3 jours)

### Jour 11 : Combat (logique serveur)

- [ ] **Tâche 50** : HP sur Player (100/100) + HP sur NPC (depuis `stats.hp` du YAML)
- [ ] **Tâche 51** : `STATUS` → `OK {"hp":80,"max_hp":100,"status":"healthy"}`
- [ ] **Tâche 52** : `ATTACK` — vérifie `hostile: true` dans le YAML (sinon `ERR 405`)
  - 💡 Formule : `damage = base + rand(min, max)` — **documente-la dans le README**
- [ ] **Tâche 53** : Contre-attaque NPC + `EVT` broadcast
- [ ] **Tâche 54** : Mort NPC → retire de la room + `EVT` broadcast
- [ ] **Tâche 55** : Mort joueur → respawn `loc.square` avec 50 HP
- [ ] **Tâche 56** : **Documente** initiative / DEFEND / FLEE dans le README

### Jours 12-13 : Quêtes (logique serveur)

⚠️ **Les quêtes elles-mêmes sont dans le YAML de ton binôme.** Toi tu codes la **mécanique**.

- [ ] **Tâche 57** : Struct `PlayerQuest{QuestID, Status, Progress}` par joueur
  - 💡 Status : `available` (proposée), `active`, `completed`
- [ ] **Tâche 58** : `QUEST <npc>` — lit la quête du YAML associée au NPC donneur
  - Si pas de quête ou déjà complétée → `ERR 406 NO_QUEST_AVAILABLE`
- [ ] **Tâche 59** : `QUESTS` — liste les quêtes actives/complétées du joueur
- [ ] **Tâche 60** : **Hook progression** dans `TAKE` (fetch) et `ATTACK` (kill)
  - 💡 Compare l'item pris / le NPC tué avec les objectifs de la quête YAML
- [ ] **Tâche 61** : **Validation de complétion**
  - Auto quand objectif atteint, ou via `TALK` au donneur
  - 💡 Documente le choix dans le README
- [ ] **Tâche 62** : **Récompense** (item / HP / gold)
  - 💡 Les récompenses sont définies dans le YAML (`reward: gold_coin`)
  - 💡 Documente la distribution dans le README

✅ **Checkpoint** : 2 quêtes de ton binôme fonctionnent de bout en bout via tes commandes.

---

## 🎯 PHASE 6 : Groupes + Chat (2 jours)

- [ ] **Tâche 63** : `Group{ID, Leader, Members []string}`
- [ ] **Tâche 64** : `GROUP CREATE` → `OK group=g1`
- [ ] **Tâche 65** : `GROUP INVITE <user>` → `EVT GROUP INVITE <leader>` à l'invité
- [ ] **Tâche 66** : `GROUP JOIN <leader>` → `EVT GROUP JOIN <user>` aux membres
- [ ] **Tâche 67** : `GROUP LEAVE` → `EVT GROUP LEAVE <user>` aux membres
- [ ] **Tâche 68** : `CHAT GLOBAL` → `EVT GLOBAL CHAT <user> <msg>` à tous
- [ ] **Tâche 69** : `CHAT ROOM` → `EVT ROOM CHAT <user> <msg>` aux voisins
- [ ] **Tâche 70** : `CHAT GROUP` → `EVT GROUP CHAT <user> <msg>` au groupe
- [ ] **Tâche 71** : `WHO` → `OK {"room":["alice","bob"],"server":5}`

✅ **Checkpoint** : serveur multi-joueurs complet selon le RFC.

---

## 🎯 PHASE 7 : Client CLI Bubble Tea (3-4 jours)

⚠️ **Elm Architecture** : pas de `fmt.Println`, pas de goroutine stdin manuelle. Tout passe par `Model` → `Update` → `View`.

### Jour 14 : Hello world Bubble Tea

- [ ] **Tâche 72** : Lis le tutoriel officiel Bubble Tea
  - Comprends `Model` / `Update` / `View`, `tea.Cmd`, `tea.Msg`
  - 💡 `tea.Cmd` s'exécute **en goroutine** sous le capot
- [ ] **Tâche 73** : Mini programme "Hello" qui quitte sur `q`/`ctrl+c`

### Jour 15 : Connexion + réception

- [ ] **Tâche 74** : Struct `Model` du CLI (toutes les données, pas de globales)
- [ ] **Tâche 75** : `Init()` → `tea.Cmd` qui fait `net.Dial("tcp", ":8080")` et renvoie `connectedMsg`
- [ ] **Tâche 76** : **Boucle de lecture réseau auto-récurrente**
  - `waitForLine(conn) tea.Cmd` → `scanner.Scan()` → `lineMsg` ou `errMsg`
  - Dans `Update` : sur `lineMsg`, traiter **puis re-renvoyer** `waitForLine`
  - 💡 Sans ce pattern, tu ne reçois qu'un seul message
- [ ] **Tâche 77** : Parsing des lignes reçues
  - `OK ` → succès (chercher `connected`, `room=...`, JSON)
  - `ERR ` → log
  - `EVT ` → router vers `chat` ou `log`
  - 💡 **N'utilise pas `shared.ParseCommand`** pour les réponses (format différent)

### Jour 16 : Interaction

- [ ] **Tâche 78** : `textinput.Model` — `Enter` envoie via `tea.Cmd` (jamais `conn.Write` dans `Update`)
- [ ] **Tâche 79** : Raccourcis clavier (`bubbles/key`)
  - `q`/`ctrl+c` → `QUIT` + `tea.Quit`
  - `l` → `LOOK`, `i` → `INVENTORY`, `Tab` → focus
  - 💡 Ne pas intercepter si `input.Focused()`
- [ ] **Tâche 80** : Choix d'interface (documente dans le README)
  - **Option A (recommandée)** : l'utilisateur tape les **commandes RFC** (`LOOK`, `MOVE north`)

### Jours 17-18 : Layout Lipgloss

- [ ] **Tâche 81** : Panneaux : Room (haut gauche), Inventory (haut droit), Chat (bas gauche), Log (bas droit), Input (bas)
- [ ] **Tâche 82** : `tea.WindowSizeMsg` → redimensionne les viewports
- [ ] **Tâche 83** : Room — parse le JSON de `LOOK`, affiche joliment
- [ ] **Tâche 84** : Chat — route `EVT GLOBAL/ROOM/GROUP CHAT` vers `chat`
- [ ] **Tâche 85** : Présence — `EVT ROOM PRESENCE ENTER/LEAVE` met à jour `players`
- [ ] **Tâche 86** : Rappel des touches en bas (optionnel)

### Jour 19 : Polish

- [ ] **Tâche 87** : Déconnexion propre (`scanner.Scan()` false → `conn.Close()` + `tea.Quit`)
- [ ] **Tâche 88** : Gestion `ERR 900` / `ERR 201` (affiche, ne quitte pas)
- [ ] **Tâche 89** : Couleurs Lipgloss sobres + capture d'écran dans le README
- [ ] **Tâche 90** : Test **interopérabilité** avec serveur d'un autre groupe

### 🚨 Pièges Bubble Tea

1. **Bloquer dans `Update`** → CLI figé. Toute I/O passe par `tea.Cmd`.
2. **`fmt.Println`** → écran corrompu. Tout passe par `View()`.
3. **`waitForLine` non ré-armé** → un seul message reçu.
4. **`tea.WindowSizeMsg` au démarrage** → initialise les viewports dessus.
5. **`textinput` focus + `q`** → conflit. Vérifie `input.Focused()`.

✅ **Checkpoint** : CLI TUI fluide, room / inventory / chat / log en temps réel.

---

## 🎯 PHASE 8 : Logging + Robustesse (2 jours)

- [ ] **Tâche 91** : `log/slog` avec `NewJSONHandler` (JSON lines)
- [ ] **Tâche 92** : Log connexions/déconnexions (IP + timestamp + username)
- [ ] **Tâche 93** : Log chaque commande reçue
- [ ] **Tâche 94** : Log chaque réponse envoyée (succès/erreur + code)
- [ ] **Tâche 95** : Log changements d'état (item, NPC, quête)
- [ ] **Tâche 96** : Anti-flood (> 20 cmd/s → `WARN` + kick)
- [ ] **Tâche 97** : Limite 1024 bytes par ligne → `ERR 900` + fermeture
- [ ] **Tâche 98** : Déconnexions brutales (échec `Write` → supprime le joueur, pas de panic)
- [ ] **Tâche 99** : Graceful shutdown (`SIGINT` → ferme toutes les connexions)

---

## 🎯 PHASE 9 : Makefile + README (1 jour)

- [ ] **Tâche 100** : `Makefile` avec `install`, `build`, `run-server`, `run-client`, `test`, `lint`, `clean`
- [ ] **Tâche 101** : Teste chaque cible
- [ ] **Tâche 102** : Ligne 1 README : `*This project has been created as part of the 42 curriculum by <login1>, <login2>*`
- [ ] **Tâche 103** : Section **Description**
- [ ] **Tâche 104** : Section **Instructions**
- [ ] **Tâche 105** : Section **Architecture** — ⚠️ **ta partie** :
  - Modèle de concurrence (1 goroutine / client, `RWMutex`, pattern helper + broadcast hors verrou)
  - Schéma ASCII
  - Justification Bubble Tea
- [ ] **Tâche 106** : Section **Protocol Implementation** (déviations + justifications)
- [ ] **Tâche 107** : Section **Combat System** (formules, initiative, DEFEND/FLEE)
- [ ] **Tâche 108** : Section **Quest System** (progression, validation, récompenses)
- [ ] **Tâche 109** : Section **World Design** — **rédigée par ton binôme**, tu la relis seulement
- [ ] **Tâche 110** : Section **Server Logging** (format JSON, événements, anti-abus)
- [ ] **Tâche 111** : Section **Group Contributions** :
  - `login1` (toi) : serveur complet + CLI Bubble Tea + validation YAML
  - `login2` (binôme) : GUI + world design (YAML complet) + tests d'intégration
- [ ] **Tâche 112** : Section **Building and Running**
- [ ] **Tâche 113** : Section **Testing**
- [ ] **Tâche 114** : Section **Resources** (avec usage de l'IA décrit)

---

## 🎯 PHASE 10 : Tests finaux + polish (2 jours)

- [ ] **Tâche 115** : 2 joueurs prennent le même item en même temps (`TAKE`)
- [ ] **Tâche 116** : Déconnexion pendant un combat
- [ ] **Tâche 117** : Commandes malformées : `MOVE`, `MOVE    `, `TAKE`, `CONNECT` sans arg → **aucun panic**
- [ ] **Tâche 118** : Item multi-mots : `TAKE healing potion`
- [ ] **Tâche 119** : Message > 1024 bytes → `ERR 900`
- [ ] **Tâche 120** : 3 clients en parallèle avec `go run -race ./cmd/server`
- [ ] **Tâche 121** : Test croisé serveur/CLI avec un autre groupe
- [ ] **Tâche 122** : `go build`, `go vet`, `golangci-lint run` propres
- [ ] **Tâche 123** : Commit final + push
- [ ] **Tâche 124** : Prépare la modification à l'oral (ajout d'une commande en 5 min)

---

## 📊 Estimation de ton temps

| Phase | Jours | Complexité |
|---|---|---|
| 0. Préparation + sync YAML | 1 | ⭐ |
| 1. Protocole | 2 | ⭐⭐ |
| 2. Serveur minimal | 3 | ⭐⭐⭐ |
| 3. Mutex + events | 2 | ⭐⭐⭐⭐ |
| **4. Chargement YAML + items** | **2** | **⭐⭐** |
| 5. Combat + quêtes | 3 | ⭐⭐⭐⭐ |
| 6. Groupes + chat | 2 | ⭐⭐ |
| **7. CLI Bubble Tea** | **3-4** | **⭐⭐⭐⭐** |
| 8. Logging | 2 | ⭐⭐⭐ |
| 9. Makefile + README | 1 | ⭐ |
| 10. Tests + polish | 2 | ⭐⭐ |
| **TOTAL** | **~23-24 jours** | |

---

## 🚨 Les 7 pièges mortels (ton périmètre)

1. **Oublier le mutex** → `concurrent map writes`. Teste avec `-race`.
2. **Envoyer sous verrou** → serveur gelé par un client lent.
3. **`defer Unlock` + `return` entre Lock et Unlock** → deadlock. Helpers courts uniquement.
4. **`filtered_direction` vide dans `handleMove`** → panic `index out of range`.
5. **Bubble Tea : bloquer dans `Update`** → CLI figé. Toute I/O via `tea.Cmd`.
6. **Bubble Tea : `waitForLine` non ré-armé** → un seul message reçu.
7. **`s.World` sous mutex** → contention inutile. Le monde est **statique**, aucun verrou.

### 🆕 Piège spécifique YAML

8. **Structs YAML incompatibles avec le binôme** → monde vide au chargement. **Synchronise le schéma en Phase 0** et fais un test de chargement **avant** d'implémenter les items/combat.

---

## 🎯 Checklist "prêt pour l'oral"

- [ ] Expliquer pourquoi `s.World` n'a **pas** besoin de mutex
- [ ] Montrer `tryRegisterPlayer` et pourquoi `sendOK` est **après** l'appel
- [ ] Expliquer le pattern broadcast : `Lock → Unlock → RLock → RUnlock → sendEvent`
- [ ] Décrire le flux Bubble Tea (`Init → Update → View`) et pourquoi `waitForLine` se ré-arme
- [ ] Ajouter une commande `HELLO` en 5 min (`handleCommand` + `handleHello`)
- [ ] Montrer où sont les logs JSON et le anti-flood
- [ ] Expliquer ta **validation YAML** (exits, NPCs, items, quests)
- [ ] Décrire **ta frontière** avec le binôme : il définit le monde, tu implémentes la **logique**