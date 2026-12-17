package web

import (
	"net/http"
	"slices"
	"strings"

	"ravazque.info/awards/internal/rules"
	"ravazque.info/awards/internal/store"
)

// galaCat is a closed category's two slides: its top three by login (no place given away), then its podium.
type galaCat struct {
	catView
	Noms  []store.Tally
	Steps []galaStep
	Total int
}

// galaStep: one place of the podium; ties share it (1, 1, 3 leaves the second empty).
type galaStep struct {
	Rank int
	Rows []store.Tally
}

type galaSec struct {
	store.Section
	Cats []galaCat
}

// adminGala: the slides shown at the gala, from the live count whether released or not (staff's votes as the panel
// shows them); the figures each category's release allows. Open categories wait: no partial result on stage.
func (s *Server) adminGala(w http.ResponseWriter, r *http.Request, wh who) {
	secs, res, err := s.resultViews(false, s.staffOpen(wh))
	if err != nil {
		s.oops(w, r, wh, err)
		return
	}
	var out []galaSec
	for _, sec := range secs {
		g := galaSec{Section: sec.Section}
		for _, c := range sec.Cats {
			if c.Phase != rules.Closed {
				continue
			}
			v := res[c.ID]
			gc := galaCat{catView: c, Total: v.Total}
			for _, t := range v.Rows {
				if t.Rank > 3 {
					break
				}
				if n := len(gc.Steps); n > 0 && gc.Steps[n-1].Rank == t.Rank {
					gc.Steps[n-1].Rows = append(gc.Steps[n-1].Rows, t)
				} else {
					gc.Steps = append(gc.Steps, galaStep{t.Rank, []store.Tally{t}})
				}
				gc.Noms = append(gc.Noms, t)
			}
			slices.SortFunc(gc.Noms, func(a, b store.Tally) int { return strings.Compare(a.Login, b.Login) })
			g.Cats = append(g.Cats, gc)
		}
		if len(g.Cats) > 0 {
			out = append(out, g)
		}
	}
	s.render(w, r, wh, "gala", http.StatusOK, map[string]any{"Sections": out,
		"Photos": s.DB.ImagesAt("user:"), "Banners": bannerURLs(s.DB.ImagesAt("banner:"))})
}
