package dao_test

import (
	"testing"

	"github.com/artalkjs/artalk/v2/internal/entity"
	"github.com/artalkjs/artalk/v2/test"
	"github.com/stretchr/testify/require"
)

func TestCreateAIAgentPreservesExplicitZeroValues(t *testing.T) {
	app, err := test.NewTestApp()
	require.NoError(t, err)
	t.Cleanup(func() { require.NoError(t, app.Cleanup()) })

	agent := entity.AIAgent{
		Name:      "Paused",
		Email:     "paused-dao@example.org",
		Enabled:   false,
		MaxRounds: 0,
	}
	require.NoError(t, app.Dao().CreateAIAgent(&agent))
	require.NotZero(t, agent.ID)

	stored := app.Dao().FindAIAgent(agent.ID)
	require.False(t, stored.Enabled)
	require.Zero(t, stored.MaxRounds)
}
