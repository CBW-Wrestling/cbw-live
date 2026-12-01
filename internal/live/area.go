package live

import (
	"context"
	"encoding/json"
	"log/slog"
	"slices"
	"strings"
)

// AreaEvent é o "evento" reservado das URLs por área: /overlay.html?mat=A
// acompanha o tapete A em qualquer evento, sem trocar o link durante o dia.
const AreaEvent = "area"

// ActiveArea devolve o estado do evento que está valendo agora no tapete
// matName. Em empate mantém o escolhido antes.
func (s *Syncer) ActiveArea(matName string) (MatState, bool) {
	s.amu.Lock()
	defer s.amu.Unlock()
	return s.activeArea(matName)
}

// areaID é a identidade de uma área: o nome do tapete sem diferenciar
// maiúsculas nem espaços nas pontas.
func areaID(matName string) string { return strings.ToUpper(strings.TrimSpace(matName)) }

// registerArea guarda o nome exibido da área. O do Arena prevalece, para os
// tópicos que os overlays já usam não mudarem; sem ele, o primeiro visto.
func (s *Syncer) registerArea(matName, sourceID string) {
	s.amu.Lock()
	defer s.amu.Unlock()
	if _, ok := s.areaNames[areaID(matName)]; !ok || sourceID == "" {
		s.areaNames[areaID(matName)] = strings.TrimSpace(matName)
	}
}

// activeArea exige s.amu.
func (s *Syncer) activeArea(matName string) (MatState, bool) {
	states := s.rankedArea(areaID(matName))
	if len(states) == 0 {
		return MatState{}, false
	}
	return states[0], true
}

// rankedArea devolve os eventos da área, o ativo primeiro. Exige s.amu.
func (s *Syncer) rankedArea(id string) []MatState {
	var states []MatState
	twoSources := false
	for _, m := range s.Store.All() {
		if areaID(m.MatName) != id {
			continue
		}
		twoSources = twoSources || (len(states) > 0 && m.Source != states[0].Source)
		states = append(states, m)
	}
	ranks := map[string][6]int64{}
	for _, m := range states {
		ranks[Key(m.EventID, m.MatName)] = s.areaRank(m, s.areaFight[id], twoSources)
	}
	slices.SortStableFunc(states, func(a, b MatState) int {
		ra, rb := ranks[Key(a.EventID, a.MatName)], ranks[Key(b.EventID, b.MatName)]
		if c := slices.Compare(rb[:], ra[:]); c != 0 {
			return c
		}
		// empate: mantém o escolhido antes
		switch s.areas[id] {
		case a.EventID:
			return -1
		case b.EventID:
			return 1
		}
		return 0
	})
	return states
}

// areaRank, em ordem de peso: tem na fila a luta carregada no placar oficial;
// evento ainda listado na fonte; com duas fontes na área, tem luta aberta;
// UWW Timing conectado; última mensagem ao vivo; tem luta aberta. Exige s.amu.
func (s *Syncer) areaRank(m MatState, loaded string, twoSources bool) (r [6]int64) {
	if s.listed == nil || s.listed[Key(m.EventID, m.MatName)] {
		r[1] = 1
		if loaded != "" && slices.ContainsFunc(m.openFights, func(f json.RawMessage) bool { return fightIDOf(f) == loaded }) {
			r[0] = 1
		}
	}
	if twoSources && m.OpenFights > 0 {
		r[2] = 1
	}
	if m.TimingAddr != "" {
		r[3] = 1
	}
	if m.LiveAt != nil {
		r[4] = m.LiveAt.UnixNano()
	}
	if m.OpenFights > 0 {
		r[5] = 1
	}
	return r
}

// publishArea repete no tópico fixo da área o que é do evento ativo. Quando o
// evento ativo muda, manda o estado completo do novo antes.
// msg nil só reavalia qual é o evento ativo.
func (s *Syncer) publishArea(ctx context.Context, matName string, eventID string, msg []byte) {
	s.amu.Lock()
	defer s.amu.Unlock()
	st, ok := s.activeArea(matName)
	if !ok {
		return
	}
	id := areaID(matName)
	if name, ok := s.areaNames[id]; ok {
		matName = name
	}
	topic := Topic(AreaEvent, matName)
	if st.EventID != s.areas[id] {
		s.areas[id] = st.EventID
		slog.Info("área: evento ativo", "mat", matName, "evento", st.EventName)
		msg, _ = json.Marshal(message{Type: "snapshot", State: &st})
	} else if msg == nil || eventID != st.EventID {
		return
	}
	if err := s.Hub.Publish(ctx, topic, msg); err != nil {
		slog.Warn("mercure: falha ao publicar", "area", matName, "err", err)
	}
}
