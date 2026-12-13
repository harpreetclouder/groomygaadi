package httpapi

import (
	"net/http"

	"github.com/groomygaadi/api/internal/gen/api"
	"github.com/groomygaadi/api/internal/platform/problem"
	"github.com/groomygaadi/api/internal/slots"
)

func (s *Server) PublicListSlots(w http.ResponseWriter, r *http.Request, params api.PublicListSlotsParams) {
	days, err := s.d.Slots.List(r.Context(), params.ZoneId, params.FromDate.Time, params.ToDate.Time)
	if err != nil {
		problem.Write(w, r, err)
		return
	}

	type dayDTO struct {
		Date  string           `json:"date"`
		Slots []api.SlotOption `json:"slots"`
	}
	out := make([]dayDTO, 0, len(days))
	for _, d := range days {
		opts := make([]api.SlotOption, 0, len(d.Slots))
		for _, opt := range d.Slots {
			if opt.Status != slots.StatusAvailable {
				continue
			}
			hint := opt.RemainingHint
			opts = append(opts, api.SlotOption{
				SlotStart:     opt.SlotStart,
				SlotEnd:       opt.SlotEnd,
				Status:        api.SlotOptionStatus(opt.Status),
				RemainingHint: &hint,
			})
		}
		out = append(out, dayDTO{Date: d.Date, Slots: opts})
	}
	writeJSON(w, http.StatusOK, map[string]any{"days": out})
}
