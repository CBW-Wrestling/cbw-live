package live

import (
	"context"
	"encoding/json"
	"log/slog"
	"slices"
	"strings"
)

// Quadro de aquecimento: a fila de cada área, já reduzida ao que a tela mostra.

// BoardTopic é o tópico Mercure do quadro de uma área.
func BoardTopic(matName string) string { return "cbw/board/" + matName }

type BoardAthlete struct {
	Name string `json:"name"`
	Club string `json:"club"`
}

type BoardFight struct {
	ID     string       `json:"id"`
	Number string       `json:"number"`
	Style  string       `json:"style"`
	Weight string       `json:"weight"`
	Class  string       `json:"class"`
	Home   BoardAthlete `json:"home"`
	Away   BoardAthlete `json:"away"`
}

type BoardBlock struct {
	Source string       `json:"source"` // "arena" | "teams"
	Fights []BoardFight `json:"fights"`
}

type Board struct {
	Mat     string       `json:"mat"`
	Current BoardBlock   `json:"current"`
	Later   []BoardBlock `json:"later"`
	// LiveFightID: preenchido quando a primeira luta é a carregada no Timing.
	LiveFightID string `json:"liveFightId"`
}

// boardFight lê os campos comuns ao Arena e ao cbw-teams (design, decisão 8).
func boardFight(raw json.RawMessage, clubs map[string]string) (BoardFight, bool) {
	var f struct {
		ID     string      `json:"id"`
		Number json.Number `json:"fightNumber"`
		Style  string      `json:"sportAlternateName"`
		Weight string      `json:"weightCategoryName"`
		Class  string      `json:"audienceName"`
		Name1  string      `json:"fighter1DisplayName"`
		Name2  string      `json:"fighter2DisplayName"`
		Full1  string      `json:"fighter1FullName"`
		Full2  string      `json:"fighter2FullName"`
		Team1  string      `json:"team1AlternateName"`
		Team2  string      `json:"team2AlternateName"`
	}
	if json.Unmarshal(raw, &f) != nil || f.ID == "" {
		return BoardFight{}, false
	}
	athlete := func(name, full, code string) BoardAthlete {
		if name == "" {
			name = full
		}
		if club := clubs[code]; club != "" {
			code = club
		}
		return BoardAthlete{Name: name, Club: code}
	}
	return BoardFight{
		ID: f.ID, Number: f.Number.String(), Style: f.Style, Weight: f.Weight, Class: f.Class,
		Home: athlete(f.Name1, f.Full1, f.Team1), Away: athlete(f.Name2, f.Full2, f.Team2),
	}, true
}

func (s *Syncer) clubNames() map[string]string {
	if s.Clubs == nil {
		return nil
	}
	return s.Clubs()
}

// Boards devolve o quadro das áreas pedidas, na ordem pedida; sem nomes, o de
// todas as áreas com tapete listado, em ordem de nome.
func (s *Syncer) Boards(mats []string) []Board {
	clubs := s.clubNames()
	s.amu.Lock()
	defer s.amu.Unlock()
	if len(mats) == 0 {
		for id, name := range s.areaNames {
			if slices.ContainsFunc(s.rankedArea(id), s.isListed) {
				mats = append(mats, name)
			}
		}
		slices.Sort(mats)
	}
	out := []Board{}
	for _, mat := range mats {
		out = append(out, s.board(mat, clubs))
	}
	return out
}

// isListed exige s.amu.
func (s *Syncer) isListed(m MatState) bool {
	return s.listed == nil || s.listed[Key(m.EventID, m.MatName)]
}

// board exige s.amu.
func (s *Syncer) board(matName string, clubs map[string]string) Board {
	id := areaID(matName)
	b := Board{Mat: strings.TrimSpace(matName), Current: BoardBlock{Fights: []BoardFight{}}, Later: []BoardBlock{}}
	if name, ok := s.areaNames[id]; ok {
		b.Mat = name
	}
	loaded := s.areaFight[id]
	var blocks []BoardBlock
	for _, m := range s.rankedArea(id) {
		if !s.isListed(m) {
			continue
		}
		block := BoardBlock{Source: sourceName(m.Source)}
		for _, raw := range m.openFights {
			f, ok := boardFight(raw, clubs)
			if !ok {
				continue
			}
			if _, done := s.finished[f.ID]; done {
				continue
			}
			if f.ID == loaded { // a carregada no Timing é a atual
				block.Fights = append([]BoardFight{f}, block.Fights...)
			} else {
				block.Fights = append(block.Fights, f)
			}
		}
		if len(block.Fights) == 0 {
			continue
		}
		// o evento ativo é o bloco principal; os demais vão juntos por fonte
		if len(blocks) > 1 {
			if j := slices.IndexFunc(blocks[1:], func(x BoardBlock) bool { return x.Source == block.Source }); j >= 0 {
				blocks[j+1].Fights = append(blocks[j+1].Fights, block.Fights...)
				continue
			}
		}
		blocks = append(blocks, block)
	}
	if len(blocks) > 0 {
		b.Current, b.Later = blocks[0], append(b.Later, blocks[1:]...)
		if b.Current.Fights[0].ID == loaded {
			b.LiveFightID = loaded
		}
	}
	return b
}

// publishBoards publica o quadro de cada área que mudou.
func (s *Syncer) publishBoards(ctx context.Context) {
	if s.Hub == nil {
		return
	}
	clubs := s.clubNames()
	s.bmu.Lock() // mantém a ordem das publicações
	defer s.bmu.Unlock()
	s.amu.Lock()
	var boards []Board
	for _, name := range s.areaNames {
		boards = append(boards, s.board(name, clubs))
	}
	s.amu.Unlock()
	for _, b := range boards {
		msg, err := json.Marshal(b)
		if err != nil || s.boards[b.Mat] == string(msg) {
			continue
		}
		if err := s.Hub.Publish(ctx, BoardTopic(b.Mat), msg); err != nil {
			slog.Warn("mercure: falha ao publicar", "quadro", b.Mat, "err", err)
			continue
		}
		s.boards[b.Mat] = string(msg)
	}
}

// setAreaFight guarda a luta carregada no placar oficial da área.
func (s *Syncer) setAreaFight(matName, fightID string) bool {
	s.amu.Lock()
	defer s.amu.Unlock()
	id := areaID(matName)
	if s.areaFight[id] == fightID {
		return false
	}
	s.areaFight[id] = fightID
	return true
}

func (s *Syncer) clearAreaFight(matName string) bool {
	s.amu.Lock()
	defer s.amu.Unlock()
	id := areaID(matName)
	_, ok := s.areaFight[id]
	delete(s.areaFight, id)
	return ok
}

// setFinished marca ou desmarca a luta como encerrada no Timing.
func (s *Syncer) setFinished(matName, fightID string, done bool) bool {
	if fightID == "" {
		return false
	}
	s.amu.Lock()
	defer s.amu.Unlock()
	if _, was := s.finished[fightID]; was == done {
		return false
	}
	if done {
		s.finished[fightID] = areaID(matName)
	} else {
		delete(s.finished, fightID)
	}
	return true
}

// pruneFinished solta a marca das lutas que a fonte já deixou de listar.
func (s *Syncer) pruneFinished() {
	open := map[string]bool{}
	for _, m := range s.Store.All() {
		for _, f := range m.openFights {
			open[areaID(m.MatName)+"/"+fightIDOf(f)] = true
		}
	}
	s.amu.Lock()
	defer s.amu.Unlock()
	for fight, area := range s.finished {
		if !open[area+"/"+fight] {
			delete(s.finished, fight)
		}
	}
}

// resolveMat acha o tapete conhecido que corresponde ao que o Timing informou,
// inclusive quando o evento é do cbw-teams.
func (s *Syncer) resolveMat(eventID, matName string) (string, string) {
	all := s.Store.All()
	for _, ev := range []string{eventID, SourceTeams + ":" + eventID} {
		for _, m := range all {
			if m.EventID == ev && areaID(m.MatName) == areaID(matName) {
				return m.EventID, m.MatName
			}
		}
	}
	return eventID, matName
}
