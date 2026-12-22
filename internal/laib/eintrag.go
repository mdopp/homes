package laib

import (
	"context"
	"strconv"
	"strings"

	"github.com/mdopp/homes/internal/protokoll"
)

// Eintrag is one Inbox entry in full, as `laib inbox <n>` answers it: the
// proposal, its card in words and what it waits for (laib#579, #1194).
// Homes reads it to talk it through on the Auftragsbrett (laib#1429).
type Eintrag struct {
	ID         int      `json:"id"`
	Actor      string   `json:"actor"`
	Reason     string   `json:"reason"`
	Status     string   `json:"status"`
	Files      []string `json:"files"`
	PR         string   `json:"pr"`
	News       []string `json:"news"`
	Empfehlung string   `json:"empfehlung"`
	Wahl       []struct {
		Label     string `json:"label"`
		Folge     string `json:"folge"`
		Vorschlag int    `json:"vorschlag"`
	} `json:"wahl"`
	Changes []struct { // the review's facts: whose key or path it touches
		Path string `json:"path"`
		Key  string `json:"key"`
	} `json:"changes"`
	Card struct {
		Summary string `json:"summary"`
		Changes []struct {
			Op   string `json:"op"`
			Text string `json:"text"`
		} `json:"changes"`
		Impact     []string `json:"impact"`
		Reversible string   `json:"reversible"`
		Why        string   `json:"why"`
		Risk       string   `json:"risk"`
		RiskWhy    string   `json:"riskWhy"`
		Warnings   []string `json:"warnings"`
	} `json:"card"`
	Wartet []struct {
		Text string `json:"text"`
	} `json:"wartet"`
}

// ErrKeinEintrag is an Inbox entry Laib does not have.
var ErrKeinEintrag = protokoll.Errorf("laib: no such inbox entry")

// InboxEintrag is entry n in full, decided or not.
func (c *Client) InboxEintrag(ctx context.Context, n int) (Eintrag, error) {
	var e Eintrag
	text, err := c.CallTyped(ctx, "inbox", map[string]any{"id": strconv.Itoa(n)})
	if err != nil {
		if strings.Contains(err.Error(), "kein Vorschlag") {
			return e, ErrKeinEintrag
		}
		return e, err
	}
	err = decodeJSON("inbox", text, &e)
	return e, err
}
