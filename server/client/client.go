package client

import (
	"context"
	"fmt"
	"strings"

	"github.com/on2itsecurity/auxo-mcp/server/config"
	"github.com/on2itsecurity/go-auxo/v2"
)

// Manager handles AUXO client creation
type Manager struct {
	config *config.Config
}

// NewManager creates a new client manager
func NewManager(cfg *config.Config) *Manager {
	return &Manager{config: cfg}
}

// CreateClient creates a new AUXO client using the Zero Trust token
func (m *Manager) CreateClient(_ context.Context) (*auxo.Client, error) {
	return m.createClientWithToken(m.config.ZTToken, "AUXO_ZT_TOKEN")
}

// CreateCaseClient creates a new AUXO client using the ticket token
func (m *Manager) CreateCaseClient(_ context.Context) (*auxo.Client, error) {
	return m.createClientWithToken(m.config.TicketToken, "AUXO_TICKET_TOKEN")
}

// createClientWithToken creates an AUXO client with the given token
func (m *Manager) createClientWithToken(token string, tokenName string) (*auxo.Client, error) {
	token = strings.TrimSpace(token)
	if token == "" {
		return nil, fmt.Errorf("missing %s: configure it before starting the server", tokenName)
	}

	client, err := auxo.NewClient(m.config.APIUrl, token, m.config.Debug)
	if err != nil {
		return nil, fmt.Errorf("failed to initialise AUXO client: %w", err)
	}

	return client, nil
}
