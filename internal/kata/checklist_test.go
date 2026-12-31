package kata

import (
	"encoding/json/v2"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestChecklistThreadDecodesAuthoritativeVerdicts(t *testing.T) {
	const first = "01ARZ3NDEKTSV4RRFFQ69G5FAV"
	const second = "01ARZ3NDEKTSV4RRFFQ69G5FAW"
	const payload = `{"issue":{"uid":"U1","project_id":7,"metadata":{"checklist":[{"id":"` + first + `","text":"Retry","done":true,"verdict":"unrelated-extension"},{"id":"` + second + `","text":"Retry","done":false}]}},"comments":[],"verification":{"checklist":[{"item_id":"` + second + `","claim":"c:000002","state":"disputed","confirmations":[],"refutations":["c:000003"]},{"item_id":"` + first + `","claim":"c:000001","state":"confirmed","confirmations":["c:000004"],"refutations":[]}]}}`
	var thread IssueThread
	require.NoError(t, json.Unmarshal([]byte(payload), &thread))
	require.Len(t, thread.Checklist, 2)
	assert.Equal(t, "U1", thread.Issue.UID)
	assert.Equal(t, first, thread.Checklist[0].ID)
	assert.True(t, thread.Checklist[0].Done)
	require.NotNil(t, thread.Checklist[0].Verdict)
	assert.Equal(t, "confirmed", thread.Checklist[0].Verdict.State)
	assert.Equal(t, second, thread.Checklist[1].ID)
	assert.False(t, thread.Checklist[1].Done)
	require.NotNil(t, thread.Checklist[1].Verdict)
	assert.Equal(t, "disputed", thread.Checklist[1].Verdict.State)

	// Older Kata returns checklist metadata but no verdict field. Preserve the
	// distinction between an unsupported verification field and a verdict.
	require.NoError(t, json.Unmarshal([]byte(`{"issue":{"uid":"U1","metadata":{"checklist":[{"id":"`+first+`","text":"Retry","done":true}]}},"comments":[]}`), &thread))
	require.Len(t, thread.Checklist, 1)
	assert.True(t, thread.Checklist[0].Done)
	assert.Nil(t, thread.Checklist[0].Verdict)
}
