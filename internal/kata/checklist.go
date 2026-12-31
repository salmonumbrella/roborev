package kata

import (
	"encoding/json/v2"

	gen "go.kenn.io/kata/pkg/client/generated"
)

// ChecklistVerdict is the additive Kata checklist verification wire shape.
// Keep the published Kata dependency until its generated client supports it.
type ChecklistVerdict struct {
	ItemID        string   `json:"item_id"`
	Claim         string   `json:"claim"`
	State         string   `json:"state"`
	Confirmations []string `json:"confirmations"`
	Refutations   []string `json:"refutations"`
}

// ChecklistStep combines the issue's stable step ID and tick with Kata's
// optional authoritative verification. An absent verdict does not mean unchecked.
type ChecklistStep struct {
	ID      string            `json:"id"`
	Text    string            `json:"text"`
	Done    bool              `json:"done"`
	Verdict *ChecklistVerdict `json:"verdict,omitempty"`
}

// IssueThread retains the existing typed response while decoding the additive
// checklist verdicts that are not yet in the released Kata client.
type IssueThread struct {
	gen.ShowIssueResponseBody
	Checklist []ChecklistStep `json:"-"`
}

func (thread *IssueThread) UnmarshalJSON(data []byte) error {
	var base gen.ShowIssueResponseBody
	if err := json.Unmarshal(data, &base); err != nil {
		return err
	}
	var extension struct {
		Issue struct {
			Metadata struct {
				Checklist []struct {
					ID   string `json:"id"`
					Text string `json:"text"`
					Done bool   `json:"done"`
				} `json:"checklist"`
			} `json:"metadata"`
		} `json:"issue"`
		Verification struct {
			Checklist []ChecklistVerdict `json:"checklist"`
		} `json:"verification"`
	}
	// Other tooling can put arbitrary values in metadata. Decode the normal
	// issue regardless, rather than letting malformed optional checklist data
	// break existing finding readback.
	*thread = IssueThread{ShowIssueResponseBody: base}
	if err := json.Unmarshal(data, &extension); err != nil {
		return nil
	}
	verdicts := make(map[string]ChecklistVerdict, len(extension.Verification.Checklist))
	for _, verdict := range extension.Verification.Checklist {
		verdicts[verdict.ItemID] = verdict
	}
	for _, raw := range extension.Issue.Metadata.Checklist {
		step := ChecklistStep{ID: raw.ID, Text: raw.Text, Done: raw.Done}
		if step.ID == "" {
			continue
		}
		if verdict, ok := verdicts[step.ID]; ok {
			step.Verdict = &verdict
		} else {
			step.Verdict = nil
		}
		thread.Checklist = append(thread.Checklist, step)
	}
	return nil
}
